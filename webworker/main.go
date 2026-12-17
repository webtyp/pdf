//go:build wasm && tinygo

package main

import (
	"webtyp.com/document"
	"webtyp.com/fetch"
	"webtyp.com/font"
	"webtyp.com/js"
	"webtyp.com/opfs"
	"webtyp.com/pdf"
)

// facesAt is where the site serves the faces the app declares (Fonts() in its root): sitec copies them to the
// root of the public folder, the same place its @font-face rules point to.
const facesAt = "/"

// main serves the PDF renderer or, when it cannot be built (the app declares no Fonts(), a face is missing, OPFS is
// closed), answers every document with that error: the page shows it instead of waiting forever.
func main() {
	family := font.AppFamily()
	if family == "" {
		js.ServeWorkerError(pdf.ErrNoAppFonts)
	}
	tf, err := pdf.LoadDeclared(font.Declare(family, facesAt), fetch.Files{})
	if err != nil {
		js.ServeWorkerError(err)
	}
	images, err := opfs.Open(document.AttachmentsFolder)
	if err != nil {
		js.ServeWorkerError(err)
	}
	js.ServeWorker(pdf.NewWorkerHandler(tf, images))
}
