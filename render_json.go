package pdf

import (
	"bytes"

	"webtyp.com/files"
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
	BlockKindImageGrid = "image_grid"
)

// ImagesFolder is the OPFS folder the browser's PDF Worker reads images from: the page writes a photo
// there (opfs.Open(pdf.ImagesFolder)) and names it in an image_grid block or in header_image.
const ImagesFolder = "pdf-images"

// defaultHeaderImageWidthMm is the logo's width when header_image_width_mm is not given.
const defaultHeaderImageWidthMm = 30

// imageGridGapMm is the space left between two images of an image_grid, in mm.
const imageGridGapMm = 2

// Supported text alignment values in BlockSpec.Align and TableCellSpec.Align.
const (
	AlignLeft    = "L"
	AlignCenter  = "C"
	AlignRight   = "R"
	AlignJustify = "J"
)

// RenderJSON decodes a DocumentSpec JSON payload using webtyp/json (zero reflection)
// and renders the PDF bytes using the flow-first Document engine.
func RenderJSON(specJSON []byte, tf Typeface, store files.ReadWriter, opts ...Option) ([]byte, error) {
	if len(bytes.TrimSpace(specJSON)) == 0 {
		return nil, ErrInvalidSpec
	}
	var spec DocumentSpec
	if err := json.Decode(specJSON, &spec); err != nil {
		return nil, Err(ErrInvalidSpec, err)
	}

	doc := NewDocument(tf, store, opts...)
	if spec.HeaderImage != "" || spec.HeaderLeft != "" || spec.HeaderRight != "" {
		ph := doc.SetPageHeader().SetLeftText(spec.HeaderLeft).SetRightText(spec.HeaderRight)
		if spec.HeaderImage != "" {
			logo, err := doc.RegisterImage(spec.HeaderImage)
			if err != nil {
				return nil, Err(ErrImageNotFound, spec.HeaderImage)
			}
			width := spec.HeaderImageWidthMm
			if width <= 0 {
				width = defaultHeaderImageWidthMm
			}
			ph.SetLeftImage(logo, width)
		}
	}
	if spec.FooterCenter != "" || spec.FooterPageTotalAlign != "" {
		pf := doc.SetPageFooter().SetCenterText(spec.FooterCenter)
		if spec.FooterPageTotalAlign != "" {
			pf.WithPageTotal(spec.FooterPageTotalAlign)
		}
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
			el := Text(b.Text)
			applyTextStyle(el, b.Bold, b.Italic, b.Size, b.Align)
			doc.Draw(el)
		case BlockKindSpace:
			ensurePage()
			doc.AddSpace(b.SpaceMm)
		case BlockKindSeparator:
			ensurePage()
			doc.AddSeparator()
		case BlockKindTable:
			ensurePage()
			renderTableBlock(doc, b)
		case BlockKindImageGrid:
			ensurePage()
			if err := renderImageGrid(doc, b); err != nil {
				return nil, err
			}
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
	tbl := Table()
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
	doc.Draw(tbl)
}

// renderImageGrid draws b.Images left to right, b.Columns per row, each as wide as its column minus a
// small gap; a row that does not fit moves to the next page whole (the table does it).
func renderImageGrid(doc *Document, b *BlockSpec) error {
	if b.Columns < 1 {
		return Err(ErrInvalidSpec, "image grid without columns")
	}
	cols := int(b.Columns)
	pageW, _ := doc.internal.GetPageSize()
	lMargin, _, rMargin, _ := doc.internal.GetMargins()
	imageW := (pageW-lMargin-rMargin)/float64(cols) - imageGridGapMm

	widths := make([]string, cols)
	for i := range widths {
		widths[i] = Sprintf("%v%%", 100/float64(cols))
	}
	tbl := Table().Cols(widths...)
	row := make([]any, 0, cols)
	for _, img := range b.Images {
		id, err := doc.RegisterImage(img.Path)
		if err != nil {
			return Err(ErrImageNotFound, img.Path)
		}
		row = append(row, Image(id).Width(imageW))
		if len(row) == cols {
			tbl.Row(row...)
			row = row[:0]
		}
	}
	if len(row) > 0 {
		for len(row) < cols {
			row = append(row, Text(""))
		}
		tbl.Row(row...)
	}
	doc.Draw(tbl)
	return nil
}
