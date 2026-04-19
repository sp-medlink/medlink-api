package docdepts

import (
	"github.com/Masterminds/squirrel"
	"github.com/sp-medlink/medlink-api/internal/doctor/repository/doctors"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

func SelectDoctorDepartment() squirrel.SelectBuilder {
	return pgxhelper.Builder.Select(
		"dd.id",
		"doc.id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"doc.education",
		"doc.experience",
		"dep.id",
		"dep.name",
		"org.id",
		"org.name",
		"dd.position",
		"dd.description",
		"dd.appt_duration_in_minutes",
		"dd.is_dept_admin",
		"dd.rating",
		"dd.is_enabled",
		"dd.is_active",
		"dd.created_at",
		"dd.updated_at",
	).From("doctors_departments dd").
		Join("doctors doc ON doc.id = dd.doctor_id").
		Join("users u ON u.id = doc.user_id").
		Join("departments dep ON dep.id = dd.department_id").
		Join("organizations org ON org.id = dep.org_id").
		Where(squirrel.Eq{"doc.verification_status": doctors.VerificationStatusApproved})
}
