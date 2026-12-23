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

// onePixelPNG is the smallest valid PNG: a logo the file field accepts.
var onePixelPNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}

// The profile form lists the logos whose profile_id it sends: a read filtered by another profile finds none, and an
// unfiltered read (the letterhead) still finds the tenant's logo.
func TestLogo_ListedOnlyUnderItsProfile(t *testing.T) {
	c := crud.LoopbackActingAs(nil, "u1", newModule(t, orm.New(mem.New()), "clinic-a", &counterIDs{}))
	var profile organization.Profile
	var err error
	c.Call(op("organization_profile", model.Create), &crud.CreateArgs{Records: []model.Model{&organization.Profile{Name: "Main Street Clinic"}}}, &profile, func(e error) { err = e })
	if err != nil {
		t.Fatal(err)
	}
	logo := &organization.Logo{ProfileId: profile.Id}
	c.(router.FileSender).SendFile(op(organization.LogoModel.Name, model.Create), logo, onePixelPNG, logo, func(e error) { err = e })
	if err != nil {
		t.Fatalf("upload logo: %v", err)
	}
	logosOf := func(profileID string) int {
		var rows organization.LogoList
		args := &crud.ReadArgs{Limit: 10}
		if profileID != "" {
			args.Filter = &organization.Logo{ProfileId: profileID}
		}
		c.Call(op(organization.LogoModel.Name, model.Read), args, &rows, func(e error) { err = e })
		if err != nil {
			t.Fatal(err)
		}
		return len(rows)
	}
	if n := logosOf(profile.Id); n != 1 {
		t.Fatalf("its profile lists %d logos, want 1", n)
	}
	if n := logosOf("another-profile"); n != 0 {
		t.Fatalf("another profile lists %d logos, want 0", n)
	}
	if n := logosOf(""); n != 1 {
		t.Fatalf("an unfiltered read finds %d logos, want 1", n)
	}
}
