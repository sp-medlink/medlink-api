package adapters

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgmgmt/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type DoctorDepartmentsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.DoctorDepartmentsRepository = (*DoctorDepartmentsRepositoryPg)(nil)

func NewDoctorDepartmentsRepositoryPg(pg *pgxpool.Pool) *DoctorDepartmentsRepositoryPg {
	return &DoctorDepartmentsRepositoryPg{pg: pg}
}

func (r *DoctorDepartmentsRepositoryPg) SetEnabledStatus(ctx context.Context, tx pgx.Tx, input domain.SetDoctorDepartmentEnabledStatusInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Update(ctx, trans, setDoctorDepartmentEnabledStatus(input))
}

func setDoctorDepartmentEnabledStatus(input domain.SetDoctorDepartmentEnabledStatusInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("doctors_departments dd").
		SetMap(squirrel.Eq{
			"is_enabled": input.IsEnabled,
			"updated_at": time.Now(),
		}).
		Suffix("FROM departments d WHERE dd.department_id = d.id AND d.org_id = ?",
			input.OrganizationID,
		)
}
