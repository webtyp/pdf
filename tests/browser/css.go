//go:build !wasm

package browser

import (
	"webtyp.com/css"
	"webtyp.com/font"
)

// Styles is the root the test site declares to sitec: the page needs no look, but it declares the font family the PDF
// Web Worker draws with (Fonts), served from the faces pdf already carries for its native tests.
type Styles struct{}

func (s *Styles) RenderCSS() *css.Stylesheet {
	return css.NewStylesheet(css.Raw("body { margin: 0; }"))
}

func (s *Styles) Fonts() font.Declaration {
	return font.Declare("Roboto", "../../fpdf/fonts")
}
