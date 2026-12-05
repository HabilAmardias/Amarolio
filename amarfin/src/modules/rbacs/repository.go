package rbacs

import (
	"amarfin/src/customerror"
	"amarfin/src/db"
	"context"
	"database/sql"
	"errors"
)

type Repository struct {
	handle db.DBTX
}

func NewRepository(handle db.DBTX) *Repository {
	return &Repository{handle}
}

func (r *Repository) FindRBAC(ctx context.Context, roleID int, privilegeID int, resourceID int) (RBAC, error) {
	query := `
	SELECT
		id,
		role_id,
		privilege_id,
		resource_id,
		created_at,
		updated_at,
		deleted_at
	FROM rbacs
	WHERE role_id = $1 AND privilege_id = $2 AND resource_id = $3 AND deleted_at IS NULL
	`
	rbac := RBAC{}
	if err := r.handle.QueryRowContext(ctx, query, roleID, privilegeID, resourceID).Scan(
		&rbac.ID,
		&rbac.RoleID,
		&rbac.PrivilegeID,
		&rbac.ResourceID,
		&rbac.CreatedAt,
		&rbac.UpdatedAt,
		&rbac.DeletedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return rbac, customerror.NewError(
				"unauthorized",
				err,
				customerror.ForbiddenAction,
			)
		}
		return rbac, customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	return rbac, nil
}
