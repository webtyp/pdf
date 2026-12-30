package pdf

import (
	"bytes"

	"webtyp.com/chart/bar"
	"webtyp.com/chart/hbar"
	"webtyp.com/chart/line"
	"webtyp.com/color"
	"webtyp.com/document"
	"webtyp.com/files"
	. "webtyp.com/fmt"
	"webtyp.com/json"
)

// defaultHeaderImageWidthMm is the logo's width when header_image_width_mm is not given.
const defaultHeaderImageWidthMm = 30

// imageGridGapMm is the space left between two images of an image_grid, in mm.
const imageGridGapMm = 2

// RenderJSON decodes a document.Doc JSON payload using webtyp/json (zero reflection)
// and renders the PDF bytes using the flow-first Document engine.
func RenderJSON(specJSON []byte, tf Typeface, store files.ReadWriter, opts ...Option) ([]byte, error) {
	if len(bytes.TrimSpace(specJSON)) == 0 {
		return nil, ErrInvalidSpec
	}
	var spec document.Doc
	if err := json.Decode(specJSON, &spec); err != nil {
		return nil, Err(ErrInvalidSpec, err)
	}
	return RenderDoc(&spec, tf, store, opts...)
}

// RenderDoc renders a declarative document.Doc into PDF bytes.
func RenderDoc(spec *document.Doc, tf Typeface, store files.ReadWriter, opts ...Option) ([]byte, error) {
	if spec == nil {
		return nil, document.ErrInvalidDoc
	}
	// The files the document brings (its photos, the letterhead's logo) go to the store first: the blocks name them by path.
	for i := range spec.Files {
		if err := store.WriteFile(spec.Files[i].Path, spec.Files[i].Data); err != nil {
			return nil, err
		}
	}
	allOpts := paperOptions(spec.Paper, opts)
	doc := NewDocument(tf, store, allOpts...)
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
		case document.BlockKindPage:
			doc.AddPage()
			hasPage = true
		case document.BlockKindH1:
			ensurePage()
			doc.AddHeader1(b.Text)
		case document.BlockKindH2:
			ensurePage()
			doc.AddHeader2(b.Text)
		case document.BlockKindH3:
			ensurePage()
			doc.AddHeader3(b.Text)
		case document.BlockKindText:
			ensurePage()
			el := Text(b.Text)
			applyTextStyle(el, b.Bold, b.Italic, b.Size, b.Align)
			doc.Draw(el)
		case document.BlockKindSpace:
			ensurePage()
			doc.AddSpace(b.SpaceMm)
		case document.BlockKindSeparator:
			ensurePage()
			doc.AddSeparator()
		case document.BlockKindTable:
			ensurePage()
			renderTableBlock(doc, b)
		case document.BlockKindImageGrid:
			ensurePage()
			if err := renderImageGrid(doc, b); err != nil {
				return nil, err
			}
		case document.BlockKindChart:
			ensurePage()
			renderChartBlock(doc, b)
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

// Engine renders document.Doc values directly into PDF bytes on the current runtime (server, CLI, or tests).
// In the browser, use webtyp.com/pdf/frontend.NewEngine so rendering runs in the PDF Web Worker.
type Engine struct {
	tf    Typeface
	store files.ReadWriter
	opts  []Option
}

// NewEngine returns an in-process document.Engine backed by webtyp/pdf.
func NewEngine(tf Typeface, store files.ReadWriter, opts ...Option) *Engine {
	return &Engine{tf: tf, store: store, opts: opts}
}

// Supports reports true for FixedCopy documents on Letter or A4 paper.
func (e *Engine) Supports(keeps document.Retention, paper document.Paper) bool {
	return keeps == document.FixedCopy && (paper == document.Letter || paper == document.A4)
}

// Render converts doc into PDF bytes and delivers them to done.
func (e *Engine) Render(doc *document.Doc, done func(document.Rendered, error)) {
	data, err := RenderDoc(doc, e.tf, e.store, e.opts...)
	if err != nil {
		done(document.Rendered{}, err)
		return
	}
	done(document.Rendered{Format: document.FormatPDF, Bytes: data}, nil)
}

func paperOptions(paper string, base []Option) []Option {
	var size Option
	switch paper {
	case document.Letter:
		size = WithPageSize(215.9, 279.4, "mm")
	case document.A4:
		size = WithPageSize(210, 297, "mm")
	case document.Roll80mm:
		size = WithPageSize(80, 297, "mm")
	default:
		return base
	}
	out := make([]Option, 0, len(base)+1)
	out = append(out, size)
	out = append(out, base...)
	return out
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
	case document.AlignCenter:
		el.AlignCenter()
	case document.AlignRight:
		el.AlignRight()
	case document.AlignJustify:
		el.Justify()
	default:
		el.AlignLeft()
	}
}

func renderTableBlock(doc *Document, b *document.Block) {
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
func renderImageGrid(doc *Document, b *document.Block) error {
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

// renderChartBlock draws a declarative BlockKindChart using webtyp/chart vector primitives.
func renderChartBlock(doc *Document, b *document.Block) {
	if len(b.ChartItems) == 0 {
		return
	}
	switch b.ChartKind {
	case document.ChartVerticalBars:
		c := bar.New(doc).Title(b.Text).Height(55)
		for _, it := range b.ChartItems {
			if it.Color != "" {
				c.AddBar(it.Value, it.Label, color.Color(it.Color))
			} else {
				c.AddBar(it.Value, it.Label, color.Color("#3e67e6"))
			}
		}
		c.Draw()
	case document.ChartLine:
		c := line.New(doc).Title(b.Text).Height(55)
		vals := make([]float64, len(b.ChartItems))
		for i, it := range b.ChartItems {
			vals[i] = it.Value
		}
		c.AddSeries(b.Text, vals, color.Color("#3e67e6"))
		c.Draw()
	default:
		c := hbar.New(doc).Title(b.Text)
		for _, it := range b.ChartItems {
			if it.Color != "" {
				c.AddBar(it.Value, it.Label, it.Detail, color.Color(it.Color))
			} else {
				c.AddBar(it.Value, it.Label, it.Detail)
			}
		}
		c.Draw()
	}
}
