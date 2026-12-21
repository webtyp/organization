// Package migrate creates and reconciles the tables of webtyp.com/organization.
package migrate

import (
	"webtyp.com/ddl"
	"webtyp.com/organization"
)

// Migrate reconciles the organization_profile and organization_logo tables.
//
//	err := migrate.Migrate(conn, compiler)
func Migrate(conn ddl.Execer, compiler ddl.Compiler) error {
	return ddl.New(conn, compiler).Sync(&organization.Profile{}, &organization.Logo{})
}
