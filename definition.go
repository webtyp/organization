package organization

import (
	"webtyp.com/input"
	"webtyp.com/model"
)

// ProfileModel is the organisation that runs the app, one row per tenant: what every printed document shows in its
// letterhead. It lives in the database, so changing a phone number never needs a new build.
//
//	&Profile{Name: "Main Street Clinic", Address: "Main St 123", Phone: "+1 555 0100"}
var ProfileModel = model.Definition{
	Name:               "organization_profile",
	PublicKind:         model.PublicOrganization,
	PublicTiming:       model.PublishedOnSave, // a phone or an address that changed is of no use to anyone while it waits
	OneRecordPerTenant: true, // its data are entered once, then edited in place
	// Every read is scoped to the tenant.
	Indexes: []model.Index{{Fields: []string{"tenant_id"}}},
	Allow:   model.Create | model.Read | model.Update,
	Rules: model.Rules{
		Create: model.HaveNoBusinessRule,
		Read:   model.HaveNoBusinessRule,
		Update: model.HaveNoBusinessRule,
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true, ServerOnly: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "name", Type: input.Text(), Label: "Name", Help: "As it is printed at the top of every document.", NotNull: true, Item: model.ItemLabel, PublicRole: model.PublicTitle,
			Permitted: model.Permitted{Letters: true, Tilde: true, Numbers: true, Spaces: true, Extra: []rune{'.', ',', '-', '(', ')', '&', '\''}, Minimum: 2, Maximum: 100}},
		{Name: "address", Type: input.Address(), Label: "Address", OmitEmpty: true, Item: model.ItemDescription, PublicRole: model.PublicAddress},
		{Name: "city", Type: input.Text(), Label: "City", Help: "City or town of the address. The public website says it in its title, so people who search the service and the city find it.", OmitEmpty: true, Item: model.ItemDescription, PublicRole: model.PublicCity,
			Permitted: model.Permitted{Letters: true, Tilde: true, Spaces: true, Extra: []rune{'.', '-', '\''}, Minimum: 2, Maximum: 60}},
		{Name: "phone", Type: input.Phone(), Label: "Phone", OmitEmpty: true, Item: model.ItemDescription, PublicRole: model.PublicPhone},
		{Name: "email", Type: input.Email(), Label: "E-mail", OmitEmpty: true, Item: model.ItemDescription, PublicRole: model.PublicEmail},
		{Name: "website", Type: input.Text(), Label: "Website", OmitEmpty: true, Item: model.ItemDescription, PublicRole: model.PublicWebsite,
			Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'.', '-', '/', ':', '_'}, Minimum: 4, Maximum: 120}},
		{Name: "updated_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

// LogoModel is the organisation's logo, one row per tenant: a raster picture (PNG, JPEG or WebP) printed beside its
// name, dropped on the organisation's own form. A file is kept only when its row is created, so changing the logo is
// deleting this row and adding a new one.
//
//	&Logo{} with the picture as the body of the create operation
var LogoModel = model.Definition{
	Name:       "organization_logo",
	PublicKind: model.PublicOrganization,
	PublicTiming: model.PublishedOnSave,
	// Every read is scoped to the tenant.
	Indexes: []model.Index{{Fields: []string{"tenant_id"}}},
	Allow:   model.Create | model.Read | model.Delete,
	// Replacing the logo is deleting it and adding another: whoever edits the profile also deletes the logo.
	StaffAlsoDeletes: true,
	Rules: model.Rules{
		Create: model.AddMyBusinessRule,
		Read:   model.AddMyBusinessRule,
		Delete: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true, ServerOnly: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "profile_id", Type: model.Text(), Ref: &ProfileModel, DB: &model.FieldDB{RefColumn: "id"}, NotNull: true, ShownInParentForm: true},
		{Name: "file", Type: input.ImageFile(1 << 20), Label: "Logo", Help: "PNG, JPEG or WebP up to 1 MB. A wide logo prints best.", Item: model.ItemLabel, PublicRole: model.PublicImage},
		{Name: "file_type", Type: model.Text(), ServerOnly: true},
		{Name: "created_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

// Definition is the module declaration mounted by appkit.App.Modules.
//
//	appkit.App{Modules: []model.ModuleDefinition{organization.Definition /* , … */}}
var Definition = model.ModuleDefinition{
	Name:     "organization",
	Entities: []model.Definition{ProfileModel, LogoModel},
}

// Domain errors.
const (
	ErrNoDB       model.Invalid  = "organization: database is required"
	ErrNoIDs      model.Invalid  = "organization: id generator is required"
	ErrNoTenant   model.Invalid  = "organization: tenant is required"
	ErrLogoExists model.Conflict = "organization: delete the current logo before adding another"
)
