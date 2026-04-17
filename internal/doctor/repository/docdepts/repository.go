package docdepts

import (
	"github.com/Masterminds/squirrel"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

func SelectDoctorDepartment() squirrel.SelectBuilder {
	return pgxhelper.Builder.Select(
		"dd.id",
		"dd.doctor_id",
		"dep.id",
		"dep.name",
		"o.id",
		"o.name",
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
		Join("departments dep ON dep.id = dd.department_id").
		Join("organizations o ON o.id = dep.org_id")
}
