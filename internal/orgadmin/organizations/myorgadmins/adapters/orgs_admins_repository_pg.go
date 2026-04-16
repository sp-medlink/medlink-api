package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/models"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgadmins/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type OrgAdminsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.OrgAdminsRepository = (*OrgAdminsRepositoryPg)(nil)

func NewOrgAdminsRepositoryPg(pg *pgxpool.Pool) *OrgAdminsRepositoryPg {
	return &OrgAdminsRepositoryPg{pg: pg}
}

func (r *OrgAdminsRepositoryPg) Create(ctx context.Context, input domain.CreateOrgAdminInput) error {
	return pgxhelper.Create(ctx, r.pg, createOrgAdmin(input))
}

func createOrgAdmin(input domain.CreateOrgAdminInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("orgs_admins").
		SetMap(squirrel.Eq{
			"org_id":   input.OrganizationID,
			"admin_id": input.UserID,
		})
}

func (r *OrgAdminsRepositoryPg) GetOne(ctx context.Context, input domain.GetOrgAdminInput) (*models.OrgAdmin, error) {
	org, err := pgxhelper.NewRL[models.OrgAdmin](models.ErrOrgAdminNotFound).GetOne(ctx, r.pg, selectOrgAdmin(input))
	if err != nil {
		return nil, err
	}

	return &org, nil
}

func selectOrgAdmin(input domain.GetOrgAdminInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"oa.org_id",
		"u.id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"oa.created_at",
		"oa.updated_at",
	).From("orgs_admins oa").
		Join("users u ON u.id = oa.admin_id")

	stmt = stmt.Where(squirrel.And{
		squirrel.Eq{"oa.org_id": input.OrganizationID},
		squirrel.Eq{"oa.admin_id": input.AdminID},
	})

	return stmt
}

func (r *OrgAdminsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyOrgAdminsInput) ([]*models.OrgAdmin, error) {
	orgs, err := pgxhelper.NewRL[models.OrgAdmin](models.ErrOrgAdminNotFound).GetMany(ctx, r.pg, selectManyOrgAdmins(input))
	if err != nil {
		return nil, err
	}

	return orgs, nil
}

func selectManyOrgAdmins(input domain.GetManyOrgAdminsInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"oa.org_id",
		"u.id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"oa.created_at",
		"oa.updated_at",
	).From("orgs_admins oa").
		Join("users u ON u.id = oa.admin_id")

	stmt = stmt.Where(squirrel.Eq{"oa.org_id": input.OrganizationID})

	return stmt
}

func (r *OrgAdminsRepositoryPg) Delete(ctx context.Context, input domain.DeleteOrgAdminInput) error {
	return pgxhelper.Delete(ctx, r.pg, deleteOrgAdmin(input))
}

func deleteOrgAdmin(input domain.DeleteOrgAdminInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("orgs_admins").
		Where(squirrel.And{
			squirrel.Eq{"org_id": input.OrganizationID},
			squirrel.Eq{"admin_id": input.AdminID},
		})
}
