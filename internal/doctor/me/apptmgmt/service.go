package apptmgmt

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/apptmgmt/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/apptmgmt/domain"
	"github.com/sp-medlink/medlink-api/internal/doctor/repository/docdepts"
	"github.com/sp-medlink/medlink-api/internal/notifications"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/pkg/livekit"
)

type Service interface {
	GetAppointment(ctx context.Context, input GetAppointmentInput) (*GetAppointmentResponse, error)
	GetManyAppointments(ctx context.Context, input GetManyAppointmentsInput) (*GetManyAppointmentsResponse, error)
	SetAppointmentOnScheduleStatus(ctx context.Context, input SetAppointmentOnScheduleStatusInput) error
	SetAppointmentStatus(ctx context.Context, input SetAppointmentStatusInput) error
	GetVCToken(ctx context.Context, input GetVCTokenInput) (*GetVCTokenResponse, error)
}

// VC token is usable only for [start-10m, start+duration+10m]. Same
// grace window as the patient side so both parties hit the same door.
const vcGracePeriod = 10 * time.Minute

// validDoctorTransitions expresses the doctor-driven half of the
// lifecycle. Patient-side cancellation is handled in myappts; this
// table is deliberately narrower than the full enum.
// `in_progress` is retained as a valid *source* state (legacy rows may
// already sit there) but is no longer a target the doctor can pick —
// the UI went from three-step (confirm → start → complete) to two-step
// (confirm → complete). Pre-existing in_progress rows can still resolve
// to completed or cancelled.
var validDoctorTransitions = map[string]map[string]bool{
	domain.StatusScheduled: {
		domain.StatusConfirmed: true,
		domain.StatusCancelled: true,
		domain.StatusNoShow:    true,
	},
	domain.StatusConfirmed: {
		domain.StatusCompleted: true,
		domain.StatusCancelled: true,
		domain.StatusNoShow:    true,
	},
	domain.StatusInProgress: {
		domain.StatusCompleted: true,
		domain.StatusCancelled: true,
	},
}

func canTransition(from, to string) bool {
	allowed, ok := validDoctorTransitions[from]
	if !ok {
		return false
	}
	return allowed[to]
}

type service struct {
	appointments      domain.AppointmentsRepository
	doctorDepartments domain.DoctorDepartmentsRepository
	users             domain.UsersRepository
	LKClient          *livekit.Client
	// Optional. When set, lifecycle transitions drop a notification
	// to the patient. Nil emitter = no-op — useful in tests.
	notifier notifications.Emitter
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
		d.users = adapters.NewUsersRepositoryPg(pg)
	}
}

func WithLivekit(client *livekit.Client) option {
	return func(d *service) {
		d.LKClient = client
	}
}

func WithNotifier(n notifications.Emitter) option {
	return func(d *service) {
		d.notifier = n
	}
}

type getDoctorDepartmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) getDoctorDepartment(ctx context.Context, input getDoctorDepartmentInput) (*docdepts.DoctorDepartment, error) {
	docDep, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if docDep.DoctorID != authdoc.GetCurrentDoctorID(ctx) {
		return nil, docdepts.ErrDocDepNotFound
	}

	return docDep, nil
}

type getAppointmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	AppointmentID      string `json:"appointment_id"`
}

func (s *service) getAppointment(ctx context.Context, input getAppointmentInput) (*domain.Appointment, error) {
	appt, err := s.appointments.GetOne(ctx, domain.GetAppointmentInput{AppointmentID: input.AppointmentID})
	if err != nil {
		return nil, err
	}

	if appt.DoctorDepartmentID != input.DoctorDepartmentID {
		return nil, domain.ErrApptNotFound
	}

	return appt, nil
}

type GetAppointmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	AppointmentID      string `json:"appointment_id"`
}

// swagger:response getAppointmentResponseForDoctor
type getAppointmentResponseWrapper struct {
	// in: body
	Body GetAppointmentResponse
}

// swagger:model GetAppointmentResponseForDoctor
type GetAppointmentResponse struct {
	Appointment *domain.Appointment `json:"appointment"`
	Patient     *domain.User        `json:"patient"`
}

func (s *service) GetAppointment(ctx context.Context, input GetAppointmentInput) (*GetAppointmentResponse, error) {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	appt, err := s.getAppointment(ctx, getAppointmentInput{DoctorDepartmentID: input.DoctorDepartmentID, AppointmentID: input.AppointmentID})
	if err != nil {
		return nil, err
	}

	user, err := s.users.GetOne(ctx, domain.GetUserInput{UserID: appt.PatientUserID})

	return &GetAppointmentResponse{Appointment: appt, Patient: user}, nil
}

// swagger:parameters getManyAppointments
type getManyAppointmentsQueryParams struct {
	// Start date (YYYY-MM-DD)
	//
	// in: query
	DateFrom string `json:"date_from"`

	// End date (YYYY-MM-DD)
	//
	// in: query
	DateTo string `json:"date_to"`
}

type GetManyAppointmentsInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	DateFrom           string `json:"date_from"`
	DateTo             string `json:"date_to"`
}

// swagger:response getManyAppointmentsResponseForDoctor
type getManyAppointmentsResponseWrapper struct {
	// in: body
	Body GetManyAppointmentsResponse
}

// swagger:model GetManyAppointmentsResponseForDoctor
type GetManyAppointmentsResponse struct {
	Appointments []*domain.Appointment `json:"appointments"`
}

func (s *service) GetManyAppointments(ctx context.Context, input GetManyAppointmentsInput) (*GetManyAppointmentsResponse, error) {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	appts, err := s.appointments.GetMany(ctx, domain.GetManyAppointmentsInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		DateFrom:           input.DateFrom,
		DateTo:             input.DateTo,
		OrderBy:            "a.date ASC, a.time ASC",
	})
	if err != nil {
		return nil, err
	}

	return &GetManyAppointmentsResponse{Appointments: appts}, nil
}

// swagger:parameters setAppointmentStatus
type setAppointmentOnScheduleStatusParamsWrapper struct {
	// in: body
	// required: true
	Body SetAppointmentOnScheduleStatusParams
}

// swagger:model
type SetAppointmentOnScheduleStatusParams struct {
	IsOnSchedule bool `json:"is_on_schedule"`
}

type SetAppointmentOnScheduleStatusInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	AppointmentID      string `json:"appointment_id"`
	IsOnSchedule       bool   `json:"is_on_schedule"`
}

func (s *service) SetAppointmentOnScheduleStatus(ctx context.Context, input SetAppointmentOnScheduleStatusInput) error {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	appt, err := s.getAppointment(ctx, getAppointmentInput{DoctorDepartmentID: input.DoctorDepartmentID, AppointmentID: input.AppointmentID})
	if err != nil {
		return err
	}

	if !appt.IsEnabled {
		return domain.ErrApptParentsInactive
	}

	if appt.IsOnSchedule == input.IsOnSchedule {
		return nil
	}

	return s.appointments.SetOnScheduleStatus(ctx, domain.SetAppointmentStatusInput{
		AppointmentID: input.AppointmentID,
		IsOnSchedule:  input.IsOnSchedule,
	})
}

// swagger:parameters setAppointmentStatus
type setAppointmentStatusParamsWrapper struct {
	// in: body
	// required: true
	Body SetAppointmentStatusParams
}

// swagger:model
type SetAppointmentStatusParams struct {
	Status             string `json:"status"`
	CancellationReason string `json:"cancellation_reason"`
}

type SetAppointmentStatusInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	AppointmentID      string `json:"appointment_id"`
	Status             string `json:"status"`
	CancellationReason string `json:"cancellation_reason"`
}

// SetAppointmentStatus moves an appointment through the doctor-driven
// lifecycle (confirm / start / complete / cancel / no-show). The
// transition table is enforced here; the DB CHECK only guards the
// enum values themselves, not which from-to pairs are legal.
func (s *service) SetAppointmentStatus(ctx context.Context, input SetAppointmentStatusInput) error {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	appt, err := s.getAppointment(ctx, getAppointmentInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		AppointmentID:      input.AppointmentID,
	})
	if err != nil {
		return err
	}

	if input.Status == "" {
		return domain.ErrApptInvalidStatus
	}
	if input.Status == appt.Status {
		return nil
	}
	if !canTransition(appt.Status, input.Status) {
		return domain.ErrApptInvalidTransition
	}

	var reason string
	if input.Status == domain.StatusCancelled {
		reason = strings.TrimSpace(input.CancellationReason)
		if reason == "" {
			return domain.ErrApptCancellationReason
		}
	}

	if err := s.appointments.SetStatus(ctx, domain.SetStatusInput{
		AppointmentID:      input.AppointmentID,
		Status:             input.Status,
		CancellationReason: reason,
		CancelledBy:        auth.GetCurrentUser(ctx).ID,
	}); err != nil {
		return err
	}

	// Notify the patient. Swallow the error — a dropped notification
	// must not fail the main operation.
	if s.notifier != nil && appt.PatientUserID != "" {
		kind, title, body := notificationCopyForStatus(input.Status, reason)
		if kind != "" {
			_ = s.notifier.Emit(ctx, notifications.EmitInput{
				UserID: appt.PatientUserID,
				Kind:   kind,
				Title:  title,
				Body:   body,
				Payload: map[string]any{
					"appointment_id":       input.AppointmentID,
					"doctor_department_id": input.DoctorDepartmentID,
					"status":               input.Status,
				},
			})
		}
	}
	return nil
}

// notificationCopyForStatus returns ("", "", "") for transitions that
// don't warrant a patient-facing notification (none today, but the
// switch is defensive).
func notificationCopyForStatus(status, reason string) (kind, title, body string) {
	switch status {
	case domain.StatusConfirmed:
		return notifications.KindApptConfirmed,
			"Appointment confirmed",
			"Your doctor confirmed your upcoming visit."
	case domain.StatusCompleted:
		return notifications.KindApptCompleted,
			"Appointment completed",
			"Your visit is marked complete. Any notes or prescriptions are in your records."
	case domain.StatusCancelled:
		b := "Your doctor cancelled the appointment."
		if reason != "" {
			b = "Your doctor cancelled the appointment. Reason: " + reason
		}
		return notifications.KindApptCancelled,
			"Appointment cancelled",
			b
	case domain.StatusNoShow:
		return notifications.KindApptNoShow,
			"Marked as no-show",
			"You were marked as no-show for your appointment."
	}
	return "", "", ""
}

type GetVCTokenInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	AppointmentID      string `json:"appointment_id"`
}

// swagger:response getVCTokenResponseForDoctor
type getVCTokenResponseWrapper struct {
	// in: body
	Body GetVCTokenResponse
}

// swagger:model GetVCTokenResponseForDoctor
type GetVCTokenResponse struct {
	Token string `json:"token"`
	URL   string `json:"url"`
}

func (s *service) GetVCToken(ctx context.Context, input GetVCTokenInput) (*GetVCTokenResponse, error) {
	docDept, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	appt, err := s.getAppointment(ctx, getAppointmentInput{DoctorDepartmentID: input.DoctorDepartmentID, AppointmentID: input.AppointmentID})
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
	// Terminal states get no token — they've ended.
	switch appt.Status {
	case domain.StatusCancelled, domain.StatusNoShow, domain.StatusCompleted:
		return nil, domain.ErrApptInactive
	}

	// TEMP-VC-WINDOW-OFF: wall-clock guard disabled for demo testing.
	// Revert by restoring the block below.
	//
	// apptStart := combineDateAndTime(appt.Date, appt.Time)
	// apptEnd := apptStart.Add(time.Duration(docDept.ApptDurationInMinutes) * time.Minute)
	// now := time.Now()
	// if now.Before(apptStart.Add(-vcGracePeriod)) || now.After(apptEnd.Add(vcGracePeriod)) {
	//     return nil, domain.ErrApptVCOutsideWindow
	// }
	_ = docDept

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

func combineDateAndTime(date, t time.Time) time.Time {
	return time.Date(
		date.Year(), date.Month(), date.Day(),
		t.Hour(), t.Minute(), t.Second(), 0,
		time.Local,
	)
}
