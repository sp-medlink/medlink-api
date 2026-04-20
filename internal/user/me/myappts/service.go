package myappts

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/internal/user/me/myappts/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/me/myappts/domain"
	"github.com/sp-medlink/medlink-api/internal/user/repository/docdepts"
	"github.com/sp-medlink/medlink-api/pkg/livekit"
)

// Grace window around an appointment's start for VC token minting.
// Lets either party join a little early and keeps the token usable
// if the visit runs slightly over.
const vcGracePeriod = 10 * time.Minute

type Service interface {
	CreateAppointment(ctx context.Context, input CreateAppointmentInput) (*CreateAppointmentResponse, error)
	GetAppointment(ctx context.Context, input GetAppointmentInput) (*GetAppointmentResponse, error)
	GetAppointmentsHistory(ctx context.Context) (*GetAppointmentsHistoryResponse, error)
	UpdateAppointment(ctx context.Context, input UpdateAppointmentInput) error
	CancelAppointment(ctx context.Context, input CancelAppointmentInput) error
	DeleteAppointment(ctx context.Context, input DeleteAppointmentInput) error
	GetVCToken(ctx context.Context, input GetVCTokenInput) (*GetVCTokenResponse, error)
}

type service struct {
	appointments      domain.AppointmentsRepository
	doctorDepartments domain.DoctorDepartmentsRepository
	schedule          domain.ScheduleRepository
	LKClient          *livekit.Client
}

var _ Service = (*service)(nil)

func NewService(opts ...option) *service {
	svc := &service{}
	for _, opt := range opts {
		opt(svc)
	}

	return svc
}

type option func(*service)

func WithPostgres(pg *pgxpool.Pool) option {
	return func(d *service) {
		d.appointments = adapters.NewAppointmentsRepositoryPg(pg)
		d.doctorDepartments = adapters.NewDoctorDepartmentsRepositoryPg(pg)
		d.schedule = adapters.NewScheduleRepositoryPg(pg)
	}
}

func WithLivekit(client *livekit.Client) option {
	return func(d *service) {
		d.LKClient = client
	}
}

// isTerminal reports whether the appointment has moved past an
// editable state. Cancel, complete and no-show are one-way doors —
// downstream mutations reject instead of updating them silently.
func isTerminal(status string) bool {
	switch status {
	case domain.StatusCancelled, domain.StatusCompleted, domain.StatusNoShow:
		return true
	}
	return false
}

type getAppointmentInput struct {
	UserID        string `json:"user_id"`
	AppointmentID string `json:"appointment_id"`
}

func (s *service) getAppointment(ctx context.Context, input getAppointmentInput) (*domain.Appointment, error) {
	appt, err := s.appointments.GetOne(ctx, domain.GetAppointmentInput{AppointmentID: input.AppointmentID})
	if err != nil {
		return nil, err
	}

	if appt.UserID != input.UserID {
		return nil, domain.ErrApptNotFound
	}

	return appt, nil
}

// swagger:parameters createAppointment
type createAppointmentParams struct {
	// in: body
	// required: true
	Body CreateAppointmentInput
}

// swagger:model
type CreateAppointmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	Date               string `json:"date"`
	Time               string `json:"time"`
	IsOnline           bool   `json:"is_online"`
}

// swagger:response createAppointmentResponse
type createAppointmentResponseWrapper struct {
	// in: body
	Body CreateAppointmentResponse
}

// swagger:model
type CreateAppointmentResponse struct {
	AppointmentID string `json:"appointment_id"`
}

func (s *service) CreateAppointment(ctx context.Context, input CreateAppointmentInput) (*CreateAppointmentResponse, error) {
	docDep, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if docDep.DoctorID == authdoc.GetCurrentDoctorID(ctx) {
		return nil, domain.ErrInvalidApptAttempt
	}
	if !docDep.IsActive || !docDep.IsEnabled {
		return nil, docdepts.ErrDocDepNotFound
	}

	// Booking guard (Phase A.2): the requested slot must live inside
	// an active `doctors_schedule` row for the right weekday. Keeps
	// patients from booking outside the doctor's published hours.
	if err := s.assertBookable(ctx, input); err != nil {
		return nil, err
	}

	apptId, err := s.appointments.Create(ctx, domain.CreateAppointmentInput{
		UserID:             auth.GetCurrentUser(ctx).ID,
		DoctorDepartmentID: input.DoctorDepartmentID,
		Date:               input.Date,
		Time:               input.Time,
		IsOnline:           input.IsOnline,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return nil, domain.ErrApptExists
			}
		}

		return nil, err
	}

	return &CreateAppointmentResponse{AppointmentID: apptId}, nil
}

// assertBookable verifies the requested (date, time) falls inside an
// active schedule slot for the doctor's weekday. Bad input (invalid
// format, outside all slots) surfaces as ErrApptNotBookable — it
// came from the client and should be a 400, not a 500.
func (s *service) assertBookable(ctx context.Context, input CreateAppointmentInput) error {
	date, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		return domain.ErrApptNotBookable
	}
	t := strings.TrimSpace(input.Time)
	if len(t) == 5 {
		t = t + ":00"
	}
	if _, err := time.Parse("15:04:05", t); err != nil {
		return domain.ErrApptNotBookable
	}

	weekday := int(date.Weekday())
	slots, err := s.schedule.GetActiveByWeekday(ctx, domain.GetScheduleByWeekdayInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		Weekday:            weekday,
	})
	if err != nil {
		return err
	}

	for _, sl := range slots {
		if t >= sl.StartTime && t < sl.EndTime {
			return nil
		}
	}
	return domain.ErrApptNotBookable
}

type GetAppointmentInput struct {
	AppointmentID string `json:"appointment_id"`
}

// swagger:response getAppointmentResponseForUser
type getAppointmentResponseWrapper struct {
	// in: body
	Body GetAppointmentResponse
}

// swagger:model GetAppointmentResponseForUser
type GetAppointmentResponse struct {
	Appointment *domain.Appointment `json:"appointment"`
}

func (s *service) GetAppointment(ctx context.Context, input GetAppointmentInput) (*GetAppointmentResponse, error) {
	appt, err := s.getAppointment(ctx, getAppointmentInput{UserID: auth.GetCurrentUser(ctx).ID, AppointmentID: input.AppointmentID})
	if err != nil {
		return nil, err
	}

	return &GetAppointmentResponse{Appointment: appt}, nil
}

// swagger:response getAppointmentsHistoryResponse
type getAppointmentsHistoryResponseWrapper struct {
	// in: body
	Body GetAppointmentsHistoryResponse
}

// swagger:model
type GetAppointmentsHistoryResponse struct {
	Appointments []*domain.Appointment `json:"appointments"`
}

func (s *service) GetAppointmentsHistory(ctx context.Context) (*GetAppointmentsHistoryResponse, error) {
	appts, err := s.appointments.GetMany(ctx, domain.GetManyAppointmentsInput{
		UserID:  auth.GetCurrentUser(ctx).ID,
		OrderBy: "a.created_at DESC",
	})
	if err != nil {
		return nil, err
	}

	return &GetAppointmentsHistoryResponse{Appointments: appts}, nil
}

// swagger:parameters updateAppointment
type updateAppointmentParamsWrapper struct {
	// in: body
	// required: true
	Body UpdateAppointmentParams
}

// swagger:model
type UpdateAppointmentParams struct {
	Date     string `json:"date"`
	Time     string `json:"time"`
	IsOnline bool   `json:"is_online"`
}

type UpdateAppointmentInput struct {
	AppointmentID string `json:"appointment_id"`
	Date          string `json:"date"`
	Time          string `json:"time"`
	IsOnline      bool   `json:"is_online"`
}

func (s *service) UpdateAppointment(ctx context.Context, input UpdateAppointmentInput) error {
	appt, err := s.getAppointment(ctx, getAppointmentInput{UserID: auth.GetCurrentUser(ctx).ID, AppointmentID: input.AppointmentID})
	if err != nil {
		return err
	}

	if !appt.IsEnabled {
		return domain.ErrApptParentsInactive
	}
	if !appt.IsOnSchedule {
		return domain.ErrApptInactive
	}
	if isTerminal(appt.Status) {
		return domain.ErrApptAlreadyTerminal
	}

	// Rescheduling runs through the same booking guard so the patient
	// can't move an appointment to a slot the doctor no longer covers.
	if err := s.assertBookable(ctx, CreateAppointmentInput{
		DoctorDepartmentID: appt.DoctorDepartmentID,
		Date:               input.Date,
		Time:               input.Time,
		IsOnline:           input.IsOnline,
	}); err != nil {
		return err
	}

	return s.appointments.Update(ctx, domain.UpdateAppointmentInput{
		AppointmentID: input.AppointmentID,
		Date:          input.Date,
		Time:          input.Time,
		IsOnline:      input.IsOnline,
	})
}

// swagger:parameters cancelAppointment
type cancelAppointmentParamsWrapper struct {
	// in: body
	// required: true
	Body CancelAppointmentParams
}

// swagger:model
type CancelAppointmentParams struct {
	Reason string `json:"reason"`
}

type CancelAppointmentInput struct {
	AppointmentID string `json:"appointment_id"`
	Reason        string `json:"reason"`
}

// CancelAppointment flips a patient's own appointment into the
// terminal `cancelled` state. Distinct from DeleteAppointment —
// cancellation preserves the history row for auditing + emailing
// the doctor, while DELETE is a hard removal.
func (s *service) CancelAppointment(ctx context.Context, input CancelAppointmentInput) error {
	reason := strings.TrimSpace(input.Reason)
	if reason == "" {
		return domain.ErrApptCancellationReason
	}

	appt, err := s.getAppointment(ctx, getAppointmentInput{UserID: auth.GetCurrentUser(ctx).ID, AppointmentID: input.AppointmentID})
	if err != nil {
		return err
	}
	if isTerminal(appt.Status) {
		return domain.ErrApptAlreadyTerminal
	}

	return s.appointments.Cancel(ctx, domain.CancelAppointmentInput{
		AppointmentID: input.AppointmentID,
		Reason:        reason,
		CancelledBy:   auth.GetCurrentUser(ctx).ID,
	})
}

type DeleteAppointmentInput struct {
	AppointmentID string `json:"appointment_id"`
}

func (s *service) DeleteAppointment(ctx context.Context, input DeleteAppointmentInput) error {
	appt, err := s.getAppointment(ctx, getAppointmentInput{UserID: auth.GetCurrentUser(ctx).ID, AppointmentID: input.AppointmentID})
	if err != nil {
		return err
	}

	if !appt.IsEnabled {
		return domain.ErrApptParentsInactive
	}
	if !appt.IsOnSchedule {
		return domain.ErrApptInactive
	}
	if isTerminal(appt.Status) {
		return domain.ErrApptAlreadyTerminal
	}

	return s.appointments.Delete(ctx, domain.DeleteAppointmentInput{AppointmentID: input.AppointmentID})
}

type GetVCTokenInput struct {
	AppointmentID string `json:"appointment_id"`
}

// swagger:response getVCTokenResponseForUser
type getVCTokenResponseWrapper struct {
	// in: body
	Body GetVCTokenResponse
}

// swagger:model GetVCTokenResponseForUser
type GetVCTokenResponse struct {
	Token string `json:"token"`
	URL   string `json:"url"`
}

func (s *service) GetVCToken(ctx context.Context, input GetVCTokenInput) (*GetVCTokenResponse, error) {
	appt, err := s.getAppointment(ctx, getAppointmentInput{UserID: auth.GetCurrentUser(ctx).ID, AppointmentID: input.AppointmentID})
	if err != nil {
		return nil, err
	}

	if !appt.IsOnline {
		return nil, domain.ErrApptNotOnline
	}
	if !appt.IsEnabled {
		return nil, domain.ErrApptParentsInactive
	}
	if !appt.IsOnSchedule {
		return nil, domain.ErrApptInactive
	}
	if isTerminal(appt.Status) {
		return nil, domain.ErrApptAlreadyTerminal
	}

	docDept, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: appt.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	// A.3 wall-clock guard: the token is usable only for
	// [start-10m, start+duration+10m]. Prevents a doctor or patient
	// from minting a valid token days in advance or well after the
	// visit ends.
	apptStart := combineDateAndTime(appt.Date, appt.Time)
	apptEnd := apptStart.Add(time.Duration(docDept.ApptDurationInMinutes) * time.Minute)
	now := time.Now()
	if now.Before(apptStart.Add(-vcGracePeriod)) || now.After(apptEnd.Add(vcGracePeriod)) {
		return nil, domain.ErrApptVCOutsideWindow
	}

	user := auth.GetCurrentUser(ctx)
	token, err := s.LKClient.GenerateToken(livekit.GenerateTokenInput{
		AppointmentID: input.AppointmentID,
		User: &livekit.UserData{
			UserID:    user.ID,
			FirstName: user.FirstName,
			LastName:  user.LastName,
		},
		Duration: time.Duration(docDept.ApptDurationInMinutes) * time.Minute,
	})

	return &GetVCTokenResponse{Token: token, URL: s.LKClient.URL}, nil
}

// combineDateAndTime stitches the separately-stored `date` + `time`
// columns back into a single wall-clock timestamp in the server's
// local timezone. The DB keeps both columns naive (no TZ) — we
// interpret them as appointment-local.
func combineDateAndTime(date, t time.Time) time.Time {
	return time.Date(
		date.Year(), date.Month(), date.Day(),
		t.Hour(), t.Minute(), t.Second(), 0,
		time.Local,
	)
}
