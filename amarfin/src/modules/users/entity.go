package users

import "amarfin/src/entity"

type (
	User struct {
		ID     string
		RoleID int
		entity.AuditTimestamp
	}
)
