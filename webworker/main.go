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

func main() {
	tf, err := pdf.LoadDeclared(font.Declare("Roboto", "/fonts/"), fetch.Files{})
	if err != nil {
		panic(err)
	}
	images, err := opfs.Open(document.AttachmentsFolder)
	if err != nil {
		panic(err)
	}
	js.ServeWorker(pdf.NewWorkerHandler(tf, images))
}
