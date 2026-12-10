package pdf_test

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"strings"
	"testing"

	"webtyp.com/document"
	"webtyp.com/files/mem"
	"webtyp.com/pdf"
)

// photoFiles returns a file store holding n JPEG photos named photo-1.jpg … photo-n.jpg and a logo.jpg,
// the way the page leaves them in document.AttachmentsFolder for the browser Worker.
func photoFiles(t testing.TB, n int) *mem.Files {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 40, 30))
	for x := 0; x < 40; x++ {
		for y := 0; y < 30; y++ {
			img.Set(x, y, color.RGBA{R: 200, G: 60, B: 60, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatalf("encoding test JPEG: %v", err)
	}
	fs := mem.New()
	if err := fs.WriteFile("logo.jpg", buf.Bytes()); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= n; i++ {
		if err := fs.WriteFile("photo-"+string(rune('0'+i))+".jpg", buf.Bytes()); err != nil {
			t.Fatal(err)
		}
	}
	return fs
}

// imagesInPDF counts the image objects written into the PDF.
func imagesInPDF(out []byte) int {
	return strings.Count(string(out), "/Subtype /Image")
}

func TestRenderJSON_ImageGridDrawsEveryImage(t *testing.T) {
	tf := loadTestTypeface(t)
	spec := []byte(`{"blocks": [
		{"kind": "h1", "text": "Panendoscopía"},
		{"kind": "image_grid", "columns": 3, "images": [
			{"path": "photo-1.jpg"}, {"path": "photo-2.jpg"}, {"path": "photo-3.jpg"}, {"path": "photo-4.jpg"}
		]}
	]}`)
	out, err := pdf.RenderJSON(spec, tf, photoFiles(t, 4))
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	if got := imagesInPDF(out); got != 4 {
		t.Fatalf("images in PDF = %d, want 4 (3 in the first row, 1 in the second)", got)
	}
}

func TestRenderJSON_HeaderImageOnEveryPage(t *testing.T) {
	tf := loadTestTypeface(t)
	spec := []byte(`{"header_image": "logo.jpg", "header_image_width_mm": 25, "header_right": "Clínica",
		"footer_center": "Calle 123 · Fono 555",
		"blocks": [{"kind": "text", "text": "uno"}, {"kind": "page"}, {"kind": "text", "text": "dos"}]}`)
	out, err := pdf.RenderJSON(spec, tf, photoFiles(t, 0))
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	if got := imagesInPDF(out); got != 1 {
		t.Fatalf("image objects = %d, want 1 (the logo, written once and drawn on both pages)", got)
	}
	if got := strings.Count(string(out), "/Type /Page\n"); got != 2 {
		t.Fatalf("pages = %d, want 2", got)
	}
}

func TestRenderJSON_MissingImageNamesIt(t *testing.T) {
	tf := loadTestTypeface(t)
	spec := []byte(`{"blocks": [{"kind": "image_grid", "columns": 2, "images": [{"path": "nope.jpg"}]}]}`)
	_, err := pdf.RenderJSON(spec, tf, photoFiles(t, 0))
	if err == nil || !strings.Contains(err.Error(), "nope.jpg") {
		t.Fatalf("err = %v, want ErrImageNotFound naming nope.jpg", err)
	}
}

func TestRenderJSON_ImageGridNeedsColumns(t *testing.T) {
	tf := loadTestTypeface(t)
	spec := []byte(`{"blocks": [{"kind": "image_grid", "images": [{"path": "photo-1.jpg"}]}]}`)
	if _, err := pdf.RenderJSON(spec, tf, photoFiles(t, 1)); err == nil {
		t.Fatal("image_grid without columns: err = nil, want ErrInvalidSpec")
	}
}

// A document that brings its photos (document.Doc.Files) draws them from an empty store: the page never writes the
// Worker's file store itself.
func TestRenderDoc_FilesTravelWithTheDocument(t *testing.T) {
	tf := loadTestTypeface(t)
	src := photoFiles(t, 2)
	photo, err := src.ReadFile("photo-1.jpg")
	if err != nil {
		t.Fatal(err)
	}
	spec := &document.Doc{
		HeaderImage: "logo.jpg",
		Blocks: []document.Block{{Kind: document.BlockKindImageGrid, Columns: 2,
			Images: []document.ImageRef{{Path: "v/1.jpg"}, {Path: "v/2.jpg"}}}},
		Files: []document.DocFile{{Path: "logo.jpg", Data: photo}, {Path: "v/1.jpg", Data: photo}, {Path: "v/2.jpg", Data: photo}},
	}
	out, err := pdf.RenderDoc(spec, tf, mem.New())
	if err != nil {
		t.Fatalf("RenderDoc: %v", err)
	}
	if got := imagesInPDF(out); got != 3 {
		t.Fatalf("images in PDF = %d, want 3 (logo and two photos)", got)
	}
}
