package pdf

import (
	"bytes"

	. "webtyp.com/fmt"
	"webtyp.com/json"
)

// Supported BlockSpec.Kind values for RenderJSON.
const (
	BlockKindPage      = "page"
	BlockKindH1        = "h1"
	BlockKindH2        = "h2"
	BlockKindH3        = "h3"
	BlockKindText      = "text"
	BlockKindSpace     = "space"
	BlockKindSeparator = "separator"
	BlockKindTable     = "table"
)

// Supported text alignment values in BlockSpec.Align and TableCellSpec.Align.
const (
	AlignLeft    = "L"
	AlignCenter  = "C"
	AlignRight   = "R"
	AlignJustify = "J"
)

// RenderJSON decodes a DocumentSpec JSON payload using webtyp/json (zero reflection)
// and renders the PDF bytes using the flow-first Document engine.
func RenderJSON(specJSON []byte, tf Typeface, opts ...Option) ([]byte, error) {
	if len(bytes.TrimSpace(specJSON)) == 0 {
		return nil, ErrInvalidSpec
	}
	var spec DocumentSpec
	if err := json.Decode(specJSON, &spec); err != nil {
		return nil, Err(ErrInvalidSpec, err)
	}

	doc := NewDocument(tf, opts...)
	if spec.HeaderLeft != "" {
		doc.SetPageHeader().SetLeftText(spec.HeaderLeft)
	}
	if spec.FooterPageTotalAlign != "" {
		doc.SetPageFooter().WithPageTotal(spec.FooterPageTotalAlign)
	}

	hasPage := false
	ensurePage := func() {
		if !hasPage {
			doc.AddPage()
			hasPage = true
		}
	}

	for i := range spec.Blocks {
		b := &spec.Blocks[i]
		switch b.Kind {
		case BlockKindPage:
			doc.AddPage()
			hasPage = true
		case BlockKindH1:
			ensurePage()
			doc.AddHeader1(b.Text)
		case BlockKindH2:
			ensurePage()
			doc.AddHeader2(b.Text)
		case BlockKindH3:
			ensurePage()
			doc.AddHeader3(b.Text)
		case BlockKindText:
			ensurePage()
			el := doc.AddText(b.Text)
			applyTextStyle(el, b.Bold, b.Italic, b.Size, b.Align)
			el.Draw()
		case BlockKindSpace:
			ensurePage()
			doc.AddSpace(b.SpaceMm)
		case BlockKindSeparator:
			ensurePage()
			doc.AddSeparator()
		case BlockKindTable:
			ensurePage()
			renderTableBlock(doc, b)
		default:
			return nil, Err(ErrUnknownBlockKind, b.Kind)
		}
	}

	if !hasPage {
		doc.AddPage()
	}

	var buf bytes.Buffer
	if err := doc.OutputTo(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func applyTextStyle(el *TextElement, bold, italic bool, size float64, align string) {
	if bold {
		el.Bold()
	}
	if italic {
		el.Italic()
	}
	if size > 0 {
		el.Size(size)
	}
	switch align {
	case AlignCenter:
		el.AlignCenter()
	case AlignRight:
		el.AlignRight()
	case AlignJustify:
		el.Justify()
	default:
		el.AlignLeft()
	}
}

func renderTableBlock(doc *Document, b *BlockSpec) {
	tbl := doc.AddTable()
	if len(b.Cols) > 0 {
		widths := make([]string, len(b.Cols))
		for i, c := range b.Cols {
			widths[i] = c.Width
		}
		tbl.Cols(widths...)
	}
	for _, r := range b.Rows {
		items := make([]any, len(r.Cells))
		for i, c := range r.Cells {
			el := Text(c.Text)
			applyTextStyle(el, c.Bold, c.Italic, 0, c.Align)
			items[i] = el
		}
		tbl.Row(items...)
	}
	tbl.Draw()
}
