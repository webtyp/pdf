// Command main is the test page of pdf's browser suite: it hands each document to the real pdf/frontend Engine (the
// PDF Web Worker built by sitec) and answers with the finished PDF, so a native test can judge it.
package main

import (
	"webtyp.com/base64"
	"webtyp.com/document"
	"webtyp.com/js"
	"webtyp.com/json"
	"webtyp.com/pdf/frontend"
)

// renderDocument(docJSON) → a promise of "pdf:<base64url>" or "error:<message>"; "null" is the nil document.
// One Engine serves the page's whole life, like the engine of an app.
func main() {
	engine := frontend.NewEngine()
	js.Global().Set("renderDocument", js.FuncOf(func(this js.Value, args []js.Value) any {
		input := args[0].String()
		executor := js.FuncOf(func(_ js.Value, p []js.Value) any {
			resolve := p[0]
			answer := func(out document.Rendered, err error) {
				if err != nil {
					resolve.Invoke("error:" + err.Error())
					return
				}
				resolve.Invoke("pdf:" + base64.URLEncode(out.Bytes))
			}
			if input == "null" {
				engine.Render(nil, answer)
				return nil
			}
			var doc document.Doc
			if err := json.Decode(input, &doc); err != nil {
				resolve.Invoke("error:" + err.Error())
				return nil
			}
			engine.Render(&doc, answer)
			return nil
		})
		return js.Global().Get("Promise").New(executor)
	}))
	select {}
}
