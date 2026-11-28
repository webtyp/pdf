//go:build wasm && tinygo

package main

import (
	"webtyp.com/font"
	"webtyp.com/js"
	"webtyp.com/pdf"
)

func main() {
	tf, err := pdf.LoadDeclared(font.Declare("Roboto", "/fonts/"))
	if err != nil {
		panic(err)
	}
	js.ServeWorker(pdf.NewWorkerHandler(tf))
}
