package docschedule

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/docschedule/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/docschedule/domain"
	"github.com/sp-medlink/medlink-api/internal/user/repository/departments"
	"github.com/sp-medlink/medlink-api/internal/user/repository/docdepts"
	"github.com/sp-medlink/medlink-api/internal/user/repository/organizations"
)

// Biggest window we'll scan — stops a caller from requesting
// "availability for the next five years" and lighting up the DB.
const maxAvailabilityRangeDays = 31

type Service interface {
	GetManyDoctorsSchedule(ctx context.Context, input GetManyDoctorsScheduleInput) (*GetManyDoctorsScheduleResponse, error)
	GetAvailableSlots(ctx context.Context, input GetAvailableSlotsInput) (*GetAvailableSlotsResponse, error)
}

type service struct {
	doctorsSchedule   domain.DoctorsScheduleRepository
	appts             domain.ApptsRepository
	organizations     domain.OrganizationsRepository
	departments       domain.DepartmentsRepository
	doctorDepartments domain.DoctorDepartmentsRepository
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
		d.doctorsSchedule = adapters.NewDoctorsScheduleRepositoryPg(pg)
		d.appts = adapters.NewApptsRepositoryPg(pg)
		d.organizations = adapters.NewOrganizationsRepositoryPg(pg)
		d.departments = adapters.NewDepartmentsRepositoryPg(pg)
		d.doctorDepartments = adapters.NewDoctorDepartmentsRepositoryPg(pg)
	}
}

type getOrganizationInput struct {
	OrganizationID string `json:"organization_id"`
}

func (s *service) getOrganization(ctx context.Context, input getOrganizationInput) (*organizations.Organization, error) {
	org, err := s.organizations.GetOne(ctx, domain.GetOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	if !org.IsActive {
		return nil, organizations.ErrOrgNotFound
	}

	return org, nil
}

type getDepartmentInput struct {
	DepartmentID   string `json:"department_id"`
	OrganizationID string `json:"organization_id"`
}

func (s *service) getDepartment(ctx context.Context, input getDepartmentInput) (*departments.Department, error) {
	dep, err := s.departments.GetOne(ctx, domain.GetDepartmentInput{DepartmentID: input.DepartmentID})
	if err != nil {
		return nil, err
	}

	if dep.OrganizationID != input.OrganizationID {
		return nil, departments.ErrDepNotFound
	}
	if !dep.IsActive {
		return nil, departments.ErrDepNotFound
	}

	return dep, nil
}

type getDoctorDepartmentInput struct {
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) getDoctorDepartment(ctx context.Context, input getDoctorDepartmentInput) (*docdepts.DoctorDepartment, error) {
	docDep, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if docDep.DepartmentID != input.DepartmentID {
		return nil, docdepts.ErrDocDepNotFound
	}
	if docDep.OrganizationID != input.OrganizationID {
		return nil, docdepts.ErrDocDepNotFound
	}
	if !docDep.IsActive {
		return nil, docdepts.ErrDocDepNotFound
	}

	return docDep, nil
}

type GetManyDoctorsScheduleInput struct {
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger:response getManyDoctorsScheduleResponse
type getManyDoctorsScheduleResponseWrapper struct {
	// in: body
	Body GetManyDoctorsScheduleResponse
}

// swagger:model
type GetManyDoctorsScheduleResponse struct {
	Schedule []*domain.DoctorSchedule `json:"schedule"`
}

func (s *service) GetManyDoctorsSchedule(ctx context.Context, input GetManyDoctorsScheduleInput) (*GetManyDoctorsScheduleResponse, error) {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	_, err = s.getDepartment(ctx, getDepartmentInput{DepartmentID: input.DepartmentID, OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	_, err = s.getDoctorDepartment(ctx, getDoctorDepartmentInput{
		OrganizationID:     input.OrganizationID,
		DepartmentID:       input.DepartmentID,
		DoctorDepartmentID: input.DoctorDepartmentID,
	})
	if err != nil {
		return nil, err
	}

	schedule, err := s.doctorsSchedule.GetMany(ctx, domain.GetManyDoctorsScheduleInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		IsActive:           true,
		OrderBy:            "ds.weekday ASC, ds.start_time ASC",
	})
	if err != nil {
		return nil, err
	}

	return &GetManyDoctorsScheduleResponse{Schedule: schedule}, nil
}

// ===== Available slots ==========================================

// swagger:parameters getAvailableSlots
type getAvailableSlotsParams struct {
	// Start date (YYYY-MM-DD)
	// in: query
	DateFrom string `json:"date_from"`
	// End date (YYYY-MM-DD, inclusive)
	// in: query
	DateTo string `json:"date_to"`
}

type GetAvailableSlotsInput struct {
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
	DateFrom           string `json:"date_from"`
	DateTo             string `json:"date_to"`
}

// swagger:model AvailableSlotsDay
type AvailableSlotsDay struct {
	Date  string   `json:"date"`  // YYYY-MM-DD
	Times []string `json:"times"` // HH:MM:SS
}

// swagger:response getAvailableSlotsResponse
type getAvailableSlotsResponseWrapper struct {
	// in: body
	Body GetAvailableSlotsResponse
}

// swagger:model
type GetAvailableSlotsResponse struct {
	Days []AvailableSlotsDay `json:"days"`
}

var (
	errInvalidDateRange = herodot.ErrBadRequest.WithReason("USER: Invalid date range (expected YYYY-MM-DD, from <= to)")
	errDateRangeTooWide = herodot.ErrBadRequest.WithReason("USER: Date range too wide (max 31 days)")
)

// GetAvailableSlots computes free times for booking by grinding the
// active schedule rows against the doctor's appointment-duration
// grid, minus already-booked slots in the range. Keeps the logic in
// memory — good enough for the < 31-day window we expose.
func (s *service) GetAvailableSlots(ctx context.Context, input GetAvailableSlotsInput) (*GetAvailableSlotsResponse, error) {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	_, err = s.getDepartment(ctx, getDepartmentInput{DepartmentID: input.DepartmentID, OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	docDep, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{
		OrganizationID:     input.OrganizationID,
		DepartmentID:       input.DepartmentID,
		DoctorDepartmentID: input.DoctorDepartmentID,
	})
	if err != nil {
		return nil, err
	}

	from, err := time.Parse("2006-01-02", input.DateFrom)
	if err != nil {
		return nil, errInvalidDateRange
	}
	to, err := time.Parse("2006-01-02", input.DateTo)
	if err != nil || to.Before(from) {
		return nil, errInvalidDateRange
	}
	if to.Sub(from).Hours()/24 > float64(maxAvailabilityRangeDays) {
		return nil, errDateRangeTooWide
	}

	schedule, err := s.doctorsSchedule.GetMany(ctx, domain.GetManyDoctorsScheduleInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		IsActive:           true,
		OrderBy:            "ds.weekday ASC, ds.start_time ASC",
	})
	if err != nil {
		return nil, err
	}
	slotsByWeekday := make(map[int][]*domain.DoctorSchedule, 7)
	for _, sl := range schedule {
		if !sl.IsEnabled || !sl.IsActive {
			continue
		}
		slotsByWeekday[sl.Weekday] = append(slotsByWeekday[sl.Weekday], sl)
	}

	booked, err := s.appts.GetBookedSlots(ctx, domain.GetBookedSlotsInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		DateFrom:           input.DateFrom,
		DateTo:             input.DateTo,
	})
	if err != nil {
		return nil, err
	}
	// Index booked (date, time) as "YYYY-MM-DD HH:MM:SS" strings so
	// lookups are O(1) while we walk each slot grid below.
	bookedKeys := make(map[string]struct{}, len(booked))
	for _, b := range booked {
		key := b.Date.Format("2006-01-02") + " " + b.Time.Format("15:04:05")
		bookedKeys[key] = struct{}{}
	}

	duration := time.Duration(docDep.ApptDurationInMinutes) * time.Minute
	if duration <= 0 {
		// Guard against a misconfigured doctor-department — the
		// grid loop would never advance otherwise.
		return &GetAvailableSlotsResponse{Days: []AvailableSlotsDay{}}, nil
	}

	var days []AvailableSlotsDay
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		weekday := int(d.Weekday())
		slots, ok := slotsByWeekday[weekday]
		if !ok {
			continue
		}
		dateStr := d.Format("2006-01-02")
		var times []string
		for _, sl := range slots {
			// Build the grid between start and end using the
			// doctor's appt duration as the step size.
			slotStart := anchor(sl.StartTime)
			slotEnd := anchor(sl.EndTime)
			for cur := slotStart; cur.Add(duration).Compare(slotEnd) <= 0; cur = cur.Add(duration) {
				timeStr := cur.Format("15:04:05")
				key := dateStr + " " + timeStr
				if _, taken := bookedKeys[key]; taken {
					continue
				}
				times = append(times, timeStr)
			}
		}
		if len(times) > 0 {
			days = append(days, AvailableSlotsDay{Date: dateStr, Times: times})
		}
	}
	if days == nil {
		days = []AvailableSlotsDay{}
	}
	return &GetAvailableSlotsResponse{Days: days}, nil
}

// anchor pins a TIME value to a stable synthetic date so we can do
// duration arithmetic on it without losing the wall-clock.
func anchor(t time.Time) time.Time {
	return time.Date(2000, 1, 1, t.Hour(), t.Minute(), t.Second(), 0, time.UTC)
}
