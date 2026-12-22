package browser_test

import (
	"strings"
	"testing"

	"webtyp.com/apptest"
	"webtyp.com/base64"
	"webtyp.com/document"
	"webtyp.com/document/conformance"
	"webtyp.com/json"
)

// pageEngine is a document.Engine that draws in the real page: each document goes to the test page, whose
// pdf/frontend Engine hands it to the PDF Web Worker (TinyGo) built by sitec, and the finished PDF comes back. The
// same conformance suite that judges the native engine (pdf/tests) judges this one (GOPUSH_GATES D7).
type pageEngine struct {
	t       *testing.T
	session *apptest.Session
}

func (e pageEngine) Supports(keeps document.Retention, paper document.Paper) bool {
	return keeps == document.FixedCopy && (paper == document.Letter || paper == document.A4)
}

func (e pageEngine) Render(doc *document.Doc, done func(document.Rendered, error)) {
	input := "null"
	if doc != nil {
		var data []byte
		if err := json.Encode(doc, &data); err != nil {
			done(document.Rendered{}, err)
			return
		}
		input = string(data)
	}
	reply := e.session.CallPageFunction("renderDocument", input)
	switch {
	case strings.HasPrefix(reply, "error:"):
		done(document.Rendered{}, errorText(strings.TrimPrefix(reply, "error:")))
	case strings.HasPrefix(reply, "pdf:"):
		bytes, err := base64.URLDecode(strings.TrimPrefix(reply, "pdf:"))
		if err != nil {
			e.t.Fatalf("the page answered a PDF that is not base64: %v", err)
		}
		if !strings.HasPrefix(string(bytes), "%PDF-") {
			e.t.Fatalf("the Worker answered %d bytes that are not a PDF", len(bytes))
		}
		done(document.Rendered{Format: document.FormatPDF, Bytes: bytes}, nil)
	default:
		e.t.Fatalf("the page answered %q, want pdf:… or error:…", reply)
	}
}

type errorText string

func (e errorText) Error() string { return string(e) }

func TestPDFEngineConformance_InThePage(t *testing.T) {
	apptest.RunStaticSite(t, ".", apptest.SiteStory{
		ID:   "H-PDF-01",
		Says: "the PDF Web Worker in a real browser passes the same engine conformance suite as the native engine",
		Run: func(site *apptest.RunningSite) {
			visitor := site.NewSession().OpenHome()
			conformance.Run(t, conformance.Factory{
				New:      func(t *testing.T) document.Engine { return pageEngine{t: t, session: visitor} },
				Supports: []document.Requirement{{Keeps: document.FixedCopy, Paper: document.Letter}, {Keeps: document.FixedCopy, Paper: document.A4}},
				Format:   document.FormatPDF,
			})
		},
	})
}
