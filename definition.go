//go:generate definitionc

package pdf

import "webtyp.com/model"

// TableCellSpecModel declares one cell inside a TableRowSpec.
var TableCellSpecModel = model.Definition{
	Name: "table_cell_spec",
	Wire: true,
	Fields: model.Fields{
		{Name: "text", Type: model.Text()},
		{Name: "bold", Type: model.Bool(), OmitEmpty: true},
		{Name: "italic", Type: model.Bool(), OmitEmpty: true},
		{Name: "align", Type: model.Text(), OmitEmpty: true},
	},
}

// TableRowSpecModel declares one row of cells inside a table block.
var TableRowSpecModel = model.Definition{
	Name: "table_row_spec",
	Wire: true,
	Fields: model.Fields{
		{Name: "cells", Type: model.StructSlice(&TableCellSpecModel)},
	},
}

// TableColSpecModel declares one column width expression (e.g. "30%", "auto", "40mm").
var TableColSpecModel = model.Definition{
	Name: "table_col_spec",
	Wire: true,
	Fields: model.Fields{
		{Name: "width", Type: model.Text()},
	},
}

// ImageRefSpecModel names one image by its path in the document's files (the store given to NewDocument). In the browser
// Worker those files are the OPFS folder ImagesFolder, where the page writes the photos.
var ImageRefSpecModel = model.Definition{
	Name: "image_ref_spec",
	Wire: true,
	Fields: model.Fields{
		{Name: "path", Type: model.Text()},
	},
}

// BlockSpecModel declares one declarative layout block rendered in flow order.
var BlockSpecModel = model.Definition{
	Name: "block_spec",
	Wire: true,
	Fields: model.Fields{
		{Name: "kind", Type: model.Text()},
		{Name: "text", Type: model.Text(), OmitEmpty: true},
		{Name: "bold", Type: model.Bool(), OmitEmpty: true},
		{Name: "italic", Type: model.Bool(), OmitEmpty: true},
		{Name: "align", Type: model.Text(), OmitEmpty: true},
		{Name: "size", Type: model.Float(), OmitEmpty: true},
		{Name: "space_mm", Type: model.Float(), OmitEmpty: true},
		{Name: "cols", Type: model.StructSlice(&TableColSpecModel), OmitEmpty: true},
		{Name: "rows", Type: model.StructSlice(&TableRowSpecModel), OmitEmpty: true},
		{Name: "columns", Type: model.Int(), OmitEmpty: true},
		{Name: "images", Type: model.StructSlice(&ImageRefSpecModel), OmitEmpty: true},
	},
}

// DocumentSpecModel is the typed JSON wire format accepted by RenderJSON and NewWorkerHandler.
var DocumentSpecModel = model.Definition{
	Name: "document_spec",
	Wire: true,
	Fields: model.Fields{
		{Name: "header_image", Type: model.Text(), OmitEmpty: true},
		{Name: "header_image_width_mm", Type: model.Float(), OmitEmpty: true},
		{Name: "header_left", Type: model.Text(), OmitEmpty: true},
		{Name: "header_right", Type: model.Text(), OmitEmpty: true},
		{Name: "footer_center", Type: model.Text(), OmitEmpty: true},
		{Name: "footer_page_total_align", Type: model.Text(), OmitEmpty: true},
		{Name: "blocks", Type: model.StructSlice(&BlockSpecModel)},
	},
}
