# Tests

| Test | Rule |
|---|---|
| [TestPDFVersionFormatting](../fmt_test.go) | Formats PDF version strings |
| [TestCompareBytes](../fpdf/compare_test.go) | Byte-level comparison of PDF buffers |
| [TestCompareBytesEdgeCases](../fpdf/compare_test.go) | Edge cases in PDF buffer comparison |
| [TestCompareBytesWithPrintDiff](../fpdf/compare_test.go) | Diff output on mismatched PDF buffers |
| [TestComparePDFFiles](../fpdf/compare_test.go) | File-level PDF comparison |
| [TestComparePDFs](../fpdf/compare_test.go) | Reader-level PDF comparison |
| [TestPDFVersionOrder](../fpdf/def_test.go) | PDF version ordering |
| [TestAutoFirstPageOpensPageOne](../fpdf/first_page_test.go) | Auto first page opens page one |
| [TestContentBeforeAddPageIsAnError](../fpdf/first_page_test.go) | Writing content before AddPage returns error |
| [TestAPI_Basic](../tests/api_test.go) | Flow-first API writes a non-empty PDF |
| [TestDocument_WithFilesWritesOutputThere](../tests/files_test.go) | Injected `files.ReadWriter` receives output without touching disk |
| [TestDocument_WithFilesMissingImage](../tests/files_test.go) | Missing image returns `files.ErrNotExist` |
| [TestDocument_AddPageFirstStillOnePage](../tests/first_page_test.go) | Calling AddPage first creates a single page |
| [TestDocument_ContentWithoutAddPageOpensFirstPage](../tests/first_page_test.go) | Content without AddPage opens page one automatically |
| [TestFonts_AllStyles](../tests/fonts_test.go) | Loads and renders all four font styles |
| [TestFonts_MissingFaceErrors](../tests/fonts_test.go) | Missing font face returns descriptive error |
| [TestFonts_SubsetsAreSmallerThanDroid](../tests/fonts_test.go) | Font subsetting produces smaller PDFs than full font |
| [TestTable](../tests/table_test.go) | Table layout renders columns and rows |
| [TestRenderJSON_ValidDocument](../tests/render_json_test.go) | Typed JSON spec renders a valid `%PDF-` document |
| [TestRenderJSON_InvalidJSON](../tests/render_json_test.go) | Malformed or empty JSON returns `ErrInvalidSpec` |
| [TestRenderJSON_UnknownBlockKind](../tests/render_json_test.go) | Unsupported block kind returns `ErrUnknownBlockKind` |
| [TestWorkerHandler_ReturnsPDFBytes](../tests/render_json_test.go) | `NewWorkerHandler` renders PDF bytes for `js.ServeWorker` |
