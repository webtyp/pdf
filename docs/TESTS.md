# Tests

| Test | Rule |
|---|---|
| [TestAPI_Basic](../tests/api_test.go) | Flow-first API writes a non-empty PDF |
| [TestAutoFirstPageOpensPageOne](../fpdf/first_page_test.go) | Auto first page opens page one |
| [TestCompareBytesEdgeCases](../fpdf/compare_test.go) | Edge cases in PDF buffer comparison |
| [TestCompareBytesWithPrintDiff](../fpdf/compare_test.go) | Diff output on mismatched PDF buffers |
| [TestCompareBytes](../fpdf/compare_test.go) | Byte-level comparison of PDF buffers |
| [TestComparePDFFiles](../fpdf/compare_test.go) | File-level PDF comparison |
| [TestComparePDFs](../fpdf/compare_test.go) | Reader-level PDF comparison |
| [TestContentBeforeAddPageIsAnError](../fpdf/first_page_test.go) | Writing content before AddPage returns error |
| [TestDocument_AddPageFirstStillOnePage](../tests/first_page_test.go) | Calling AddPage first creates a single page |
| [TestDocument_ContentWithoutAddPageOpensFirstPage](../tests/first_page_test.go) | Content without AddPage opens page one automatically |
| [TestDocument_WithFilesMissingImage](../tests/files_test.go) | Missing image returns `files.ErrNotExist` |
| [TestDocument_WithFilesWritesOutputThere](../tests/files_test.go) | Injected `files.ReadWriter` receives output without touching disk |
| [TestFonts_AllStyles](../tests/fonts_test.go) | Loads and renders all four font styles |
| [TestFonts_MissingFaceErrors](../tests/fonts_test.go) | Missing font face returns descriptive error |
| [TestFonts_SubsetsAreSmallerThanDroid](../tests/fonts_test.go) | Font subsetting produces smaller PDFs than full font |
| [TestPDFVersionFormatting](../fmt_test.go) | Formats PDF version strings |
| [TestPDFVersionOrder](../fpdf/def_test.go) | PDF version ordering |
| [TestRenderJSON_InvalidJSON](../tests/render_json_test.go) | Malformed or empty JSON returns `ErrInvalidSpec` |
| [TestRenderJSON_UnknownBlockKind](../tests/render_json_test.go) | Unsupported block kind returns `ErrUnknownBlockKind` |
| [TestRenderJSON_ValidDocument](../tests/render_json_test.go) | Typed JSON spec renders a valid `%PDF-` document |
| [TestTable](../tests/table_test.go) | Table layout renders columns and rows |
| [TestWorkerHandler_ReturnsPDFBytes](../tests/render_json_test.go) | `NewWorkerHandler` renders PDF bytes for `js.ServeWorker` |
| [TestRenderJSON_ImageGridDrawsEveryImage](../tests/render_json_images_test.go) | every image of the grid is in the PDF |
| [TestRenderDoc_FilesTravelWithTheDocument](../tests/render_json_images_test.go) | the photos and logo a document brings (`Doc.Files`) are drawn from an empty store |
| [TestRenderJSON_HeaderImageOnEveryPage](../tests/render_json_images_test.go) | the logo is written once and drawn on every page; the footer line too |
| [TestRenderJSON_MissingImageNamesIt](../tests/render_json_images_test.go) | a missing image is an error that names it |
| [TestRenderJSON_ImageGridNeedsColumns](../tests/render_json_images_test.go) | an image grid without columns is refused |
| [TestEngine_NewestWaitingDocumentWins](../frontend/renderer_test.go) | while the Worker draws, only the newest waiting document is sent next |
| [TestEngine_WorkerErrorReachesTheCallerAndTheNextRenderStartsAFreshWorker](../frontend/renderer_test.go) | a Worker error reaches the caller, and the next document goes to a new Worker |
| [TestDraw_UnsupportedRowArgumentReachesTheDocument](../tests/draw_test.go) | `doc.Draw(pdf.Table().Row(42))` leaves an error on the document (`doc.Err() != nil`) |
| [TestDraw_ChainsTextAndTable](../tests/draw_test.go) | `doc.Draw(pdf.Text(…)).Draw(pdf.Table()…)` draws both with no error |
| [TestPDFEngineConformance](../tests/engine_conformance_test.go) | `pdf.NewEngine` passes `document/conformance` for FixedCopy on Letter and A4 |
| [TestRenderDoc_LetterVsA4PageSize](../tests/render_json_test.go) | `WithPageSize` sets real Letter (`612x792 pt`) vs A4 (`595.28x841.89 pt`) MediaBox |

`tests/browser/` is a module of its own (GOPUSH_GATES D7): `TestPDFEngineConformance_InThePage` runs the same `document/conformance` suite against the real PDF Web Worker in Chrome through `pdf/frontend`.
