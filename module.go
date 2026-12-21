package organization

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/orm"
)

// Module keeps the data of the organisation of one tenant.
type Module struct {
	db       *orm.DB
	ids      model.IDGenerator
	tenantID string
}

// New validates dependencies and creates the organization module.
//
//	m, err := organization.New(db, ids, "main-clinic")
func New(db *orm.DB, ids model.IDGenerator, tenantID string) (*Module, error) {
	switch {
	case db == nil:
		return nil, ErrNoDB
	case ids == nil:
		return nil, ErrNoIDs
	case tenantID == "":
		return nil, ErrNoTenant
	}
	return &Module{db: db, ids: ids, tenantID: tenantID}, nil
}

// StoreProfile returns the tenant-scoped store of organization_profile.
func (m *Module) StoreProfile() crud.Store {
	return orm.TenantStore(m.db, m.tenantID, m.ids)
}

// StoreLogo returns the tenant-scoped store of organization_logo.
func (m *Module) StoreLogo() crud.Store {
	return orm.TenantStore(m.db, m.tenantID, m.ids)
}
