# webtyp/pdf
<img src="docs/img/badges.svg">

## Overview

This library is designed for web rendering with WebAssembly. It is optimized for TinyGo compatibility, with all standard library components that are not compatible with TinyGo being removed or replaced.

The rendering engine (`fpdf/`) is adapted from [gofpdf](https://github.com/jung-kurt/gofpdf), not a fork kept in sync with upstream: the legacy Type1/AFM font lineage and `internal/` machinery were removed, and the public surface was rebuilt around a typed, WASM-safe API (`LoadDeclared`, `Canvas`, `color.Color`) — see `docs/ARCHITECTURE.md`.

## New Flow-First Layout API

TwPDF now features a declarative, flow-first API that prioritizes composition over absolute positioning.

### Example

```go
import (
	"webtyp.com/disk"
	"webtyp.com/font"
	"webtyp.com/pdf"
)

// Declare the font family and path
d := font.Declare("Roboto", "fonts/")
tf, err := pdf.LoadDeclared(d, disk.Files{}) // in a browser Worker: fetch.Files{}
if err != nil {
	panic(err)
}

// Create a new document: it reads images from and writes its output to the store you pass
doc := pdf.NewDocument(tf, disk.Files{})
doc.AddPage()

doc.Draw(pdf.Table().
    Cols("30%", "auto").
    Row("Key", "Value").
    Row("Name", "John Doe"),
)

doc.WritePdf("output.pdf")
```

Nothing reaches the page until `doc.Draw` receives it: `pdf.Text`, `pdf.Image` and `pdf.Table` only build.

See `examples/contract_layout/main.go` for a full example.

## Browser: photos, logo and live preview

The PDF is drawn in the Web Worker `/pdf.worker.js` (built by `sitec` from [webworker/main.go](webworker/main.go)). It draws with the family the app declares in its `Fonts()` (`font.Declare("<Family>", "<folder>")`): `sitec` copies those faces to the site root and links the family into `pdf.wasm` (`font.AppFamily`). An app that prints PDFs declares `Fonts()`; without it, or with a face missing, every document is answered with the error (`ErrNoAppFonts`, or the missing file) and the page shows it.
The page never sends image bytes: it writes each image to the OPFS folder `pdf.ImagesFolder`, and the document names
it by path. `frontend.Renderer` (`webtyp.com/pdf/frontend`, browser only) draws the newest document only: while one is
being drawn, later ones replace each other.

```go
// in a goroutine started by the page (OPFS waits for the browser)
images, err := opfs.Open(pdf.ImagesFolder)
if err != nil {
	return
}
_ = images.WriteFile("visit-42/1.jpg", photo) // photo from media/frontend Stream.TakePhoto
r := frontend.NewRenderer(func(doc []byte, err error) { /* show doc */ })
r.Render(&pdf.DocumentSpec{
	HeaderImage:  "logo.png",
	HeaderRight:  "Unidad de Gastroscopía",
	FooterCenter: "Calle 123 · Fono 555",
	Blocks: []pdf.BlockSpec{
		{Kind: pdf.BlockKindH1, Text: "Panendoscopía"},
		{Kind: pdf.BlockKindImageGrid, Columns: 4, Images: []pdf.ImageRefSpec{{Path: "visit-42/1.jpg"}}},
	},
})
```

Source: [render_json.go](render_json.go) (`image_grid`, header logo), [frontend/renderer.go](frontend/renderer.go).
