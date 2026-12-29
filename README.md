# organization
<img src="docs/img/badges.svg">

The organisation that runs the app: name, address, city, phone, email, website and logo, editable without recompiling; feeds the letterhead of every printed document.

Each tenant has one profile (`organization_profile`) and at most one logo (`organization_logo`, a picture shown inside the profile form). A second profile or a second logo is refused: the data are edited, the logo is deleted and replaced.

## Use it in an app

```go
// config/app.go — Modules
organization.Definition,

// config/backend/backend.go
{Name: organization.Definition.Name, Build: func(d backend.Deps) (model.ModuleNaming, error) {
	return organization.New(d.DB, d.IDs, d.TenantID)
}},

// config/backend/migrations.go
{Name: "organization", Run: organizationmigrate.Migrate}, // webtyp.com/organization/migrate

// config/browser.go — the screen, and organizationui.ID in the system menu
{Name: organization.Definition.Name, Screens: organizationui.Screens}, // webtyp.com/organization/ui
```

`ui.Screens` reads the profile and the logo at startup and after every change, and hands them to `d.Documents.SetLetterhead`: name → `Letterhead.Unit`, address · city · phone · email · website → `Letterhead.Footer`, logo → `Letterhead.Logo`. Every document renderer the app obtained with `Require` uses the new letterhead from its next render. A letterhead that could not be read makes each render fail with that error instead of printing without it.

Last link: the code (`go doc webtyp.com/organization`, `go doc webtyp.com/organization/ui`).
