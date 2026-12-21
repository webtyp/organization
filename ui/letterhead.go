package ui

import (
	"webtyp.com/document"
	"webtyp.com/model"
)

// Logo file names by picture type: printhtml writes the picture inline and names its type from the extension.
const (
	logoPNG  = "organization-logo.png"
	logoJPEG = "organization-logo.jpg"
	logoWebP = "organization-logo.webp"
)

// logoPath names the logo after the type the server read from its bytes; false for a type no engine can draw.
func logoPath(mime string) (string, bool) {
	switch mime {
	case "image/png":
		return logoPNG, true
	case "image/jpeg":
		return logoJPEG, true
	case "image/webp":
		return logoWebP, true
	}
	return "", false
}

// letterheadOf turns the organisation's row (its name and, joined, address · phone · e-mail · website) and its logo
// into the letterhead of every printed document. No row yet: an empty letterhead.
func letterheadOf(profiles []model.Item, logo []byte, mime string) (document.Letterhead, error) {
	var l document.Letterhead
	if len(profiles) > 0 {
		l.Unit = profiles[0].Label
		l.Footer = profiles[0].Description
	}
	if len(logo) == 0 {
		return l, nil
	}
	path, ok := logoPath(mime)
	if !ok {
		return document.Letterhead{}, errLogoType
	}
	l.Logo = document.DocFile{Path: path, Data: logo}
	return l, nil
}
