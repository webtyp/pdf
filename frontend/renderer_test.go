package frontend

import (
	"strings"
	"testing"

	"webtyp.com/document"
	"webtyp.com/js"
)

func TestEngine_NewestWaitingDocumentWins(t *testing.T) {
	var sent []string
	var got []string
	e := &Engine{
		post: func(data []byte) { sent = append(sent, string(data)) },
	}
	collect := func(out document.Rendered, err error) {
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if out.Format != document.FormatPDF {
			t.Fatalf("got format %q, want PDF", out.Format)
		}
		got = append(got, string(out.Bytes))
	}
	e.Render(&document.Doc{HeaderLeft: "a"}, collect) // sent now
	e.Render(&document.Doc{HeaderLeft: "b"}, collect) // waits
	e.Render(&document.Doc{HeaderLeft: "c"}, collect) // replaces b
	if len(sent) != 1 || !strings.Contains(sent[0], `"a"`) {
		t.Fatalf("sent while busy = %v, want only a", sent)
	}
	e.reply(&js.Message{Data: []byte("pdf-a")}, nil)
	if len(sent) != 2 || !strings.Contains(sent[1], `"c"`) {
		t.Fatalf("sent after the first reply = %v, want a then c (b dropped)", sent)
	}
	e.reply(&js.Message{Data: []byte("pdf-c")}, nil)
	if len(sent) != 2 {
		t.Fatalf("sent after the last reply = %d documents, want 2", len(sent))
	}
	if len(got) != 2 || got[0] != "pdf-a" || got[1] != "pdf-c" {
		t.Fatalf("PDFs handed back = %v, want [pdf-a pdf-c]", got)
	}
	e.Render(&document.Doc{HeaderLeft: "d"}, collect) // idle again: sent at once
	if len(sent) != 3 {
		t.Fatalf("Render when idle did not send: %d documents sent, want 3", len(sent))
	}
}
