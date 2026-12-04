package frontend

import (
	"strings"
	"testing"

	"webtyp.com/js"
	"webtyp.com/pdf"
)

func TestRenderer_NewestWaitingDocumentWins(t *testing.T) {
	var sent []string
	var got []string
	r := &Renderer{
		post: func(data []byte) { sent = append(sent, string(data)) },
		done: func(doc []byte, err error) { got = append(got, string(doc)) },
	}
	r.Render(&pdf.DocumentSpec{HeaderLeft: "a"}) // sent now
	r.Render(&pdf.DocumentSpec{HeaderLeft: "b"}) // waits
	r.Render(&pdf.DocumentSpec{HeaderLeft: "c"}) // replaces b
	if len(sent) != 1 || !strings.Contains(sent[0], `"a"`) {
		t.Fatalf("sent while busy = %v, want only a", sent)
	}
	r.reply(&js.Message{Data: []byte("pdf-a")}, nil)
	if len(sent) != 2 || !strings.Contains(sent[1], `"c"`) {
		t.Fatalf("sent after the first reply = %v, want a then c (b dropped)", sent)
	}
	r.reply(&js.Message{Data: []byte("pdf-c")}, nil)
	if len(sent) != 2 {
		t.Fatalf("sent after the last reply = %d documents, want 2", len(sent))
	}
	if len(got) != 2 || got[0] != "pdf-a" || got[1] != "pdf-c" {
		t.Fatalf("PDFs handed back = %v, want [pdf-a pdf-c]", got)
	}
	r.Render(&pdf.DocumentSpec{HeaderLeft: "d"}) // idle again: sent at once
	if len(sent) != 3 {
		t.Fatalf("Render when idle did not send: %d documents sent, want 3", len(sent))
	}
}
