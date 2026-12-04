package pdf_test

import (
	"os"
	"testing"

	"webtyp.com/disk"
	"webtyp.com/font"
	"webtyp.com/pdf"
)

func TestAPI_Basic(t *testing.T) {
	const out = "test_api.pdf"
	_ = os.Remove(out)

	d := font.Declare("Roboto", fontDir)
	tf, err := pdf.LoadDeclared(d, disk.Files{})
	if err != nil {
		t.Fatalf("loading typeface: %v", err)
	}

	doc := pdf.NewDocument(tf, disk.Files{})
	doc.SetPageHeader().SetLeftText("Test Header")
	doc.SetPageFooter().WithPageTotal("R")
	doc.AddPage()
	doc.AddHeader1("Hello World")
	doc.Draw(pdf.Text("This is a test document."))
	doc.SpaceBefore(10)
	doc.Draw(pdf.Text("Another paragraph.").Bold().AlignRight())

	writeErr := doc.WritePdf(out)
	if writeErr != nil {
		t.Fatalf("WritePdf failed: %v", writeErr)
	}

	st, err := os.Stat(out)
	if err != nil {
		t.Fatalf("stat %s: %v", out, err)
	}
	if st.Size() == 0 {
		t.Fatalf("PDF %s is empty", out)
	}
}
