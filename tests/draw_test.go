package pdf_test

import (
	"testing"

	"webtyp.com/disk"
	"webtyp.com/pdf"
)

func TestDraw_UnsupportedRowArgumentReachesTheDocument(t *testing.T) {
	doc := pdf.NewDocument(loadTestTypeface(t), disk.Files{})
	doc.AddPage()

	doc.Draw(pdf.Table().Row(42))

	if doc.Err() == nil {
		t.Fatal("a table row with an int must leave an error on the document")
	}
}

func TestDraw_ChainsTextAndTable(t *testing.T) {
	doc := pdf.NewDocument(loadTestTypeface(t), disk.Files{})
	doc.AddPage()

	doc.Draw(pdf.Text("Conclusión").Bold()).Draw(pdf.Table().Cols("50%", "50%").Row("Paciente", "Ana"))

	if err := doc.Err(); err != nil {
		t.Fatalf("Err() = %v, want nil", err)
	}
}
