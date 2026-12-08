package pdf_test

import (
	"testing"

	"webtyp.com/document"
	"webtyp.com/document/conformance"
	"webtyp.com/files/mem"
	"webtyp.com/pdf"
)

func TestPDFEngineConformance(t *testing.T) {
	tf := loadTestTypeface(t)
	conformance.Run(t, conformance.Factory{
		New: func(t *testing.T) document.Engine {
			return pdf.NewEngine(tf, mem.New())
		},
		Supports: []document.Requirement{
			{Keeps: document.FixedCopy, Paper: document.Letter},
			{Keeps: document.FixedCopy, Paper: document.A4},
		},
		Format: document.FormatPDF,
	})
}
