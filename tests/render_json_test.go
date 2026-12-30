package pdf_test

import (
	"strings"
	"testing"

	"webtyp.com/context"
	"webtyp.com/document"
	"webtyp.com/disk"
	"webtyp.com/files/mem"
	"webtyp.com/font"
	"webtyp.com/js"
	"webtyp.com/pdf"
)

func loadTestTypeface(t testing.TB) pdf.Typeface {
	t.Helper()
	tf, err := pdf.LoadDeclared(font.Declare(font.Family("Roboto"), fontDir), disk.Files{})
	if err != nil {
		t.Fatalf("loading typeface: %v", err)
	}
	return tf
}

func TestRenderJSON_ValidDocument(t *testing.T) {
	tf := loadTestTypeface(t)
	spec := []byte(`{
		"header_left": "Invoice #1042",
		"footer_page_total_align": "R",
		"blocks": [
			{"kind": "h1", "text": "Clinical Summary"},
			{"kind": "h2", "text": "Details"},
			{"kind": "text", "text": "Generated from typed JSON spec.", "bold": true, "align": "L"},
			{"kind": "space", "space_mm": 4},
			{"kind": "separator"},
			{"kind": "table", "cols": [{"width": "40%"}, {"width": "auto"}], "rows": [
				{"cells": [{"text": "Item", "bold": true}, {"text": "Amount", "bold": true, "align": "R"}]},
				{"cells": [{"text": "Consultation"}, {"text": "$45.00", "align": "R"}]}
			]}
		]
	}`)

	out, err := pdf.RenderJSON(spec, tf, mem.New())
	if err != nil {
		t.Fatalf("RenderJSON failed: %v", err)
	}
	if !strings.HasPrefix(string(out), "%PDF-") {
		t.Fatalf("expected PDF header, got %q", out[:min(16, len(out))])
	}
}

func TestRenderJSON_InvalidJSON(t *testing.T) {
	tf := loadTestTypeface(t)
	if _, err := pdf.RenderJSON([]byte(`{broken`), tf, mem.New()); err == nil {
		t.Fatal("expected error for malformed JSON, got nil")
	}
	if _, err := pdf.RenderJSON(nil, tf, mem.New()); err == nil {
		t.Fatal("expected error for empty JSON, got nil")
	}
}

func TestRenderJSON_UnknownBlockKind(t *testing.T) {
	tf := loadTestTypeface(t)
	spec := []byte(`{"blocks": [{"kind": "video", "text": "nope"}]}`)
	if _, err := pdf.RenderJSON(spec, tf, mem.New()); err == nil {
		t.Fatal("expected error for unknown block kind, got nil")
	}
}

func TestWorkerHandler_ReturnsPDFBytes(t *testing.T) {
	tf := loadTestTypeface(t)
	h := pdf.NewWorkerHandler(tf, mem.New())
	spec := []byte(`{"blocks": [{"kind": "h1", "text": "Worker PDF"}]}`)
	reply, err := h.OnMessage(context.Background(), &js.Message{Data: spec})
	if err != nil {
		t.Fatalf("OnMessage failed: %v", err)
	}
	if reply == nil || !strings.HasPrefix(string(reply.Data), "%PDF-") {
		t.Fatalf("expected PDF bytes from worker handler, got %+v", reply)
	}
}

func TestRenderDoc_LetterVsA4PageSize(t *testing.T) {
	tf := loadTestTypeface(t)
	letterBytes, err := pdf.RenderDoc(&document.Doc{
		Keeps:  document.FixedCopy,
		Paper:  document.Letter,
		Blocks: []document.Block{{Kind: document.BlockKindH1, Text: "Letter"}},
	}, tf, mem.New())
	if err != nil {
		t.Fatalf("RenderDoc Letter: %v", err)
	}
	if !strings.Contains(string(letterBytes), "/MediaBox [0 0 612.00 792.00]") {
		t.Fatalf("expected Letter MediaBox [0 0 612.00 792.00] in PDF output")
	}

	a4Bytes, err := pdf.RenderDoc(&document.Doc{
		Keeps:  document.FixedCopy,
		Paper:  document.A4,
		Blocks: []document.Block{{Kind: document.BlockKindH1, Text: "A4"}},
	}, tf, mem.New())
	if err != nil {
		t.Fatalf("RenderDoc A4: %v", err)
	}
	if !strings.Contains(string(a4Bytes), "/MediaBox [0 0 595.28 841.89]") {
		t.Fatalf("expected A4 MediaBox [0 0 595.28 841.89] in PDF output")
	}
}
