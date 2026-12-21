package ui

import (
	"webtyp.com/document"
	"webtyp.com/fetch"
	"webtyp.com/image/favicon"
	"webtyp.com/lang"
	"webtyp.com/model"
	org "webtyp.com/organization"
	"webtyp.com/router"
	"webtyp.com/view"
)

// Screens declares the organisation screen and keeps the letterhead of d.Documents in step with what it holds: read
// once when the app starts and again after every change, so a new phone number is on the next voucher. Until a logo
// is uploaded the letterhead carries the app's own (docs/logo/logo.png).
//
//	view.ModuleBrowser{Screens: ui.Screens}
func Screens(d view.BrowserDeps) []view.Screen {
	// d.Caller already shares the page's records: both views see each other's changes (a logo dropped on the form).
	profiles := profileView(d.Caller, view.WithDescription(descOrganization))
	logos := logoView(d.Caller)
	sync := &letterheadSync{profiles: profiles, logos: logos, catalog: d.Documents}
	profiles.OnChange(sync.refresh)
	logos.OnChange(sync.refresh)
	profiles.Reload(sync.loaded)
	logos.Reload(sync.loaded)

	return []view.Screen{{
		ID:         ID,
		Label:      Label,
		Icon:       ID,
		Permission: model.ResourceOf(&org.ProfileModel),
		Presenter:  profiles,
	}}
}

func profileView(caller router.Caller, opts ...view.Option) view.Presenter {
	l := view.NewCallerLister(caller, view.Ops{Module: org.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &org.ProfileList{} })
	all := append([]view.Option{view.WithTitle(lang.Translate(Label).String())}, opts...)
	return view.New(l, &org.Profile{}, all...)
}

func logoView(caller router.Caller) view.Presenter {
	l := view.NewCallerLister(caller, view.Ops{Module: org.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &org.LogoList{} })
	return view.New(l, &org.Logo{})
}

// letterheadSync puts the organisation's data and logo on the documents catalog.
type letterheadSync struct {
	profiles view.Presenter
	logos    view.Presenter
	catalog  *document.Catalog
}

// loaded runs after each first read: a read that failed is reported by every document (SetLetterhead).
func (s *letterheadSync) loaded(err error) {
	if err != nil {
		s.catalog.SetLetterhead(document.Letterhead{}, err)
		return
	}
	s.refresh()
}

func (s *letterheadSync) refresh() {
	profiles := s.profiles.Items()
	logos := s.logos.Items()
	if len(logos) == 0 {
		s.appLogo(profiles)
		return
	}
	reader, ok := s.logos.(view.FileReader)
	if !ok {
		s.catalog.SetLetterhead(document.Letterhead{}, view.ErrNoFileDownload)
		return
	}
	reader.ReadFile(logos[0].ID, func(file []byte, mime string, err error) {
		if err != nil {
			s.catalog.SetLetterhead(document.Letterhead{}, err)
			return
		}
		s.catalog.SetLetterhead(letterheadOf(s.profiles.Items(), file, mime))
	})
}

// appLogo puts the app's own logo on the letterhead while the organisation has uploaded none: the picture sitec builds
// from docs/logo/logo.png, transparency kept. An app without it prints the name alone.
func (s *letterheadSync) appLogo(profiles []model.Item) {
	fetch.Get("/"+favicon.LargestIcon).Send(func(resp *fetch.Response, err error) {
		if err != nil || resp.Status != 200 {
			s.catalog.SetLetterhead(letterheadOf(profiles, nil, ""))
			return
		}
		s.catalog.SetLetterhead(letterheadOf(profiles, resp.Body(), "image/png"))
	})
}
