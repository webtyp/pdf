package pdf_test

import (
	"testing"

	"webtyp.com/pdf"
)

// benchPhotos measures a report with n photos in a 4-column grid, the size of a real panendoscopy
// (10 is the ESGE minimum, 20 a long exam): go test -bench Photos -run ^$ ./tests/
// The fonts are read from disk, so it runs natively; the browser figure is taken in the live app.
func benchPhotos(b *testing.B, n int) {
	tf := loadTestTypeface(b)
	fs := photoFiles(b, 9)
	images := ""
	for i := 0; i < n; i++ {
		if i > 0 {
			images += ","
		}
		images += `{"path": "photo-` + string(rune('1'+i%9)) + `.jpg"}`
	}
	spec := []byte(`{"header_image": "logo.jpg", "blocks": [{"kind": "h1", "text": "Panendoscopía"},
		{"kind": "image_grid", "columns": 4, "images": [` + images + `]}]}`)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := pdf.RenderJSON(spec, tf, fs); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRenderJSON_Photos10(b *testing.B) { benchPhotos(b, 10) }
func BenchmarkRenderJSON_Photos20(b *testing.B) { benchPhotos(b, 20) }
