package rbacs

import "amarfin/src/entity"

type (
	RBAC struct {
		ID          int
		RoleID      int
		PrivilegeID int
		ResourceID  int
		entity.AuditTimestamp
	}
)
