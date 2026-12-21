// Package buildassets hands the build the icon of the organisation screen: only its reference reaches the browser.
package buildassets

import (
	"webtyp.com/organization/ui"
	"webtyp.com/svg"
	"webtyp.com/svg/sprite"
)

// buildingPath draws a building, the organisation that runs the app.
const buildingPath = "M4 21V5a2 2 0 0 1 2-2h8a2 2 0 0 1 2 2v4h2a2 2 0 0 1 2 2v10h2v1H2v-1h2Zm2 0h3v-4h2v4h3V5H6v16Zm10 0h2V11h-2v10ZM8 7h2v2H8V7Zm4 0h2v2h-2V7Zm-4 4h2v2H8v-2Zm4 0h2v2h-2v-2Z"

// IconSvg hands the build the organisation icon.
func IconSvg() *sprite.Sprite {
	return sprite.NewSprite(sprite.Define(svg.Icon(ui.ID), "0 0 24 24", sprite.Path(buildingPath)))
}
