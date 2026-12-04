---
PLAN: "feat!: one way to draw — doc.Draw(pdf.Text(…)), AddText/AddImage/AddTable removed (ARCHITECTURE P70 = A)"
EXECUTOR: local
REVIEWER: none
---

> Read AGENTS.md at the repo root before any change.
> **Finish by yourself:** when the delivery check passes, stop and report; never ask whether to proceed. Never run
> `git reset`, `git restore`, `git checkout -- <file>` or `git stash`: the working tree holds uncommitted work of another
> wave (below) that must survive.

# Plan: `pdf` — one verb that draws (ARCHITECTURE P70 = A, 2026-12-04)

## Where you work — read first

- Repo `webtyp/pdf`, **branch `ficha-fotos`**, in the working tree as it is. It already carries **uncommitted** changes of
  FICHA_CLINICA_DOCUMENTOS F2 (image grid, logo header, `Renderer`, `lang.json`…). They are not yours: keep them, do not
  commit, do not publish. This plan was verified on top of them.
- Nothing is committed or published by this plan (owner rule: local work with `replace`, publication later in order).

## Why

`doc.AddText("…")` without `.Draw()` compiles, returns no error and draws nothing (found in the F0 measurement of
`mjosefa-cms` FICHA_CLINICA_DOCUMENTOS). `AddText`, `AddImage` and `AddTable` return a builder that only draws on
`.Draw()`, while `AddHeader1/2/3`, `AddSpace`, `AddSeparator` and `AddPage` draw at once: two forms, and one can be
forgotten. After this plan a forgotten draw **cannot be written**: the builders have no `Draw()`, only the document does,
and it takes the built element.

```go
// before: compiles, draws nothing
doc.AddText("Conclusión").Bold()
// after: the only way
doc.Draw(pdf.Text("Conclusión").Bold())
doc.Draw(pdf.Image(logo).Width(20))
doc.Draw(pdf.Table().Cols("30%", "70%").Row("Paciente", name))
```

## Ecosystem search

Reuse the constructors that already exist: `pdf.Text` (`element.go:25`), `pdf.Image` (`element.go:172`); new:
`pdf.Table()` (replaces `Document.AddTable`), the `pdf.Block` interface and `Document.Draw(Block)` (replaces the empty
`Document.Draw()` placeholder, `document.go:270`). Nothing equivalent exists elsewhere in `webtyp`.

## Design gate

1. **Prior art.** `fpdf` (vendored here in `fpdf/`) draws at once on every call (`Cell`, `MultiCell`), read in this repo;
   [maroto](https://github.com/johnfercher/maroto) builds rows and adds them with `m.AddRows(...)` (unverified);
   [unidoc creator](https://pkg.go.dev/github.com/unidoc/unipdf/v3/creator) uses `c.Draw(drawable)` with built paragraphs
   and tables (unverified). This plan follows the last two: build, then one verb draws.
2. **Novice names.** `doc.Draw(pdf.Text(…))` reads «draw this text»; `pdf.Table()` matches `pdf.Text`/`pdf.Image`;
   `Block` is «what goes in the page flow».
3. **Ledger.** Concepts −1 (no «flow element that remembers its document»); ways to put text on a page 2 → 1; call site
   same length.
4. **Where.** Only `pdf`.
5. **Deletes.** `Document.AddText`, `Document.AddImage`, `Document.AddTable`, `TextElement.Draw`, `ImageElement.Draw`,
   `TableBuilder.Draw`, the `doc` field of `TextElement`/`ImageElement`/`TableBuilder`, and the empty `Document.Draw()`.
   Kept (they draw at once, nothing to forget): `AddHeader1/2/3`, `AddSpace`, `SpaceBefore`, `AddSeparator`, `AddPage`.

## Stage 1 — apply the verified diff

Apply [PLAN_STAGE_1_DIFF.md](PLAN_STAGE_1_DIFF.md) exactly. Summary of what it does, so you can check it:

| File | Change |
|---|---|
| `element.go` | new `type Block interface{ drawBlock(d *Document) }`; `TextElement`/`ImageElement` lose `doc`; their `Draw()` becomes `drawBlock(d *Document)` (same body, no return) |
| `document.go` | `Draw(b Block) *Document` replaces the placeholder (returns at once when `d.err != nil`); `AddText`, `AddImage` deleted |
| `table_layout.go` | `func Table() *TableBuilder` replaces `AddTable`; field `doc` → `err` (an unsupported `Row` argument is kept and reported by `Draw` through `doc.addError`); `Draw()` → `drawBlock(doc)`; `resolveWidths(doc, availW)` takes the document |
| `render_json.go` | `doc.Draw(el)`, `Table()`, `doc.Draw(tbl)` (three sites) |
| `cmd/demo/main.go`, `examples/contract_layout/main.go`, `web/ui/pdf.go` (adds the `webtyp.com/pdf` import), `tests/api_test.go`, `tests/fonts_test.go`, `tests/table_test.go` | call sites rewritten to `doc.Draw(pdf.…)` |
| `tests/draw_test.go` (new) | `TestDraw_UnsupportedRowArgumentReachesTheDocument`, `TestDraw_ChainsTextAndTable` |

Deletion checks (each must print nothing):

```bash
grep -rn "AddText\|AddImage\|AddTable" --include=*.go .
grep -rn "func (t \*TextElement) Draw\|func (i \*ImageElement) Draw\|func (t \*TableBuilder) Draw\|func (d \*Document) Draw()" --include=*.go .
```

## Stage 2 — tests index

Add to `docs/TESTS.md` (header `| Test | Rule |`):

```
| [TestDraw_UnsupportedRowArgumentReachesTheDocument](../tests/draw_test.go) | `doc.Draw(pdf.Table().Row(42))` leaves an error on the document (`doc.Err() != nil`) |
| [TestDraw_ChainsTextAndTable](../tests/draw_test.go) | `doc.Draw(pdf.Text(…)).Draw(pdf.Table()…)` draws both with no error |
```

## Stage 3 — docs

- `README.md` lines 33–37: the example becomes
  ```go
  doc.Draw(pdf.Table().
      Cols("30%", "auto").
      Row("Key", "Value").
      Row("Name", "John Doe"),
  )
  ```
  and one sentence under it: «Nothing reaches the page until `doc.Draw` receives it: `pdf.Text`, `pdf.Image` and
  `pdf.Table` only build.»
- `docs/ARCHITECTURE.md`: in its abstractions section, one bullet: `Block` (`Text`, `Image`, `Table`) and
  `Document.Draw(Block)` as the one way to place content in the flow; headers, spaces, separators and pages still draw at
  once.
- Do not edit `docs/LAST_PLAN_EXECUTED.md` (history).

## Delivery check

```bash
go install webtyp.com/devflow/cmd/gotest@latest
export PATH="$PATH:$(go env GOPATH)/bin"
gotest
```

`gotest` green (vet, style, race, tests, wasm, tests index) and both deletion greps empty. A tree that does not compile
or whose tests did not run is a failed delivery. Report the `gotest` line and the list of files changed.

## Out of scope (recorded in ARCHITECTURE D84)

Consumers that call the removed methods, updated when they move to the published version: `veltylabs/cotizaciones`
(`render.go`, `numberer.go`; on `pdf` v0.1.48), `veltylabs/contracts` (`mantprev.go`, `numberer.go`; v0.1.30),
`veltylabs/report-monjitaschillan.cl` (`report/R01-professional-workload.go`, not a git repo).

| Stage | Files |
|---|---|
| 1 | `element.go`, `document.go`, `table_layout.go`, `render_json.go`, `cmd/demo/main.go`, `examples/contract_layout/main.go`, `web/ui/pdf.go`, `tests/api_test.go`, `tests/fonts_test.go`, `tests/table_test.go`, `tests/draw_test.go` |
| 2 | `docs/TESTS.md` |
| 3 | `README.md`, `docs/ARCHITECTURE.md` |
