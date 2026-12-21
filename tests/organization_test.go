package tests

import (
	"strings"
	"testing"

	"webtyp.com/crud"
	filesmem "webtyp.com/files/mem"
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/organization"
	"webtyp.com/orm"
	"webtyp.com/router"
	"webtyp.com/storage/mem"
)

type counterIDs struct{ n int }

func (c *counterIDs) NewID() string {
	c.n++
	return "id-" + fmt.Convert(c.n).String()
}

func newModule(t *testing.T, db *orm.DB, tenant string, ids *counterIDs) *organization.Module {
	t.Helper()
	crud.SetDefaultFiles(filesmem.New())
	m, err := organization.New(db, ids, tenant)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func op(entity string, action model.Action) router.Operation {
	return router.Operation{Module: organization.ModelName, Entity: entity, Action: action}
}

func createProfile(c router.Caller, p *organization.Profile) error {
	var out organization.Profile
	var err error
	c.Call(op("organization_profile", model.Create), &crud.CreateArgs{Records: []model.Model{p}}, &out, func(e error) { err = e })
	return err
}

// The organisation has its data once: a second row is refused, the first is edited instead.
func TestProfile_SecondRowIsRefused(t *testing.T) {
	c := crud.LoopbackActingAs(nil, "u1", newModule(t, orm.New(mem.New()), "clinic-a", &counterIDs{}))

	if err := createProfile(c, &organization.Profile{Name: "Main Street Clinic", Address: "Main St 123"}); err != nil {
		t.Fatalf("first row: %v", err)
	}
	err := createProfile(c, &organization.Profile{Name: "Another Clinic"})
	if model.KindOf(err) != model.ErrorConflict || !strings.Contains(err.Error(), string(organization.ErrProfileExists)) {
		t.Fatalf("second row error = %v, want ErrProfileExists", err)
	}
}

// Each tenant has its own organisation: one tenant's data never blocks or shows in another's.
func TestProfile_EachTenantHasItsOwn(t *testing.T) {
	db := orm.New(mem.New())
	ids := &counterIDs{} // one database, one id sequence: the app has a single generator
	a := crud.LoopbackActingAs(nil, "u1", newModule(t, db, "clinic-a", ids))
	b := crud.LoopbackActingAs(nil, "u1", newModule(t, db, "clinic-b", ids))

	if err := createProfile(a, &organization.Profile{Name: "Clinic A"}); err != nil {
		t.Fatalf("tenant a: %v", err)
	}
	if err := createProfile(b, &organization.Profile{Name: "Clinic B"}); err != nil {
		t.Fatalf("tenant b, whose organisation has no data yet: %v", err)
	}
}

// New refuses a missing dependency with its own error.
func TestNew_RefusesMissingDependencies(t *testing.T) {
	db := orm.New(mem.New())
	if _, err := organization.New(nil, &counterIDs{}, "t"); err != organization.ErrNoDB {
		t.Fatalf("nil db: %v", err)
	}
	if _, err := organization.New(db, nil, "t"); err != organization.ErrNoIDs {
		t.Fatalf("nil ids: %v", err)
	}
	if _, err := organization.New(db, &counterIDs{}, ""); err != organization.ErrNoTenant {
		t.Fatalf("empty tenant: %v", err)
	}
}
