package ui

import "webtyp.com/fmt"

// errLogoType: the stored logo is of a type no document engine draws (the field only accepts PNG, JPEG and WebP).
var errLogoType = fmt.Err("logo", "type", "not", "supported")
