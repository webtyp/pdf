---
PLAN: "feat: typed JSON document wire API and lazy WASM Web Worker handler"
EXECUTOR: local
REVIEWER: none
---

> Read AGENTS.md at the repo root before any change.
> **Finish by yourself:** when the delivery check passes, commit, push and open the pull request. Never ask whether to
> proceed or finalize — nobody answers, and a session that waits ends without your work.
> **Rama de trabajo:** `feat/frontend-js` (crear desde `main` antes de editar; nunca tocar `main` hasta cerrar la ola).

# Plan — `webtyp/pdf` (Fase 2 de `FRONTEND_JS_MASTER_PLAN`)

Objetivo: dotar a `webtyp/pdf` de una API JSON tipada (`model.Definition` con `Wire: true`, cero `reflect`, generada con `definitionc`) que permita generar un PDF desde un payload JSON (`RenderJSON`) y exponerlo como un Web Worker TinyGo WASM perezoso (`/pdf.wasm`) mediante `js.ServeWorker`, invocable desde el frontend JS sin bloquear el hilo principal.

## Tools

```bash
go install webtyp.com/devflow/cmd/gotest@latest
go install webtyp.com/definitionc/cmd/definitionc@latest
go install webtyp.com/lang/cmd/langc@latest
export PATH="$PATH:$(go env GOPATH)/bin"
export GOPRIVATE="webtyp.com/*,github.com/veltylabs/*"
export GOFLAGS="-mod=mod"
```

## Ecosystem search

- Buscado en `~/Dev/Project/webtyp`: `webtyp/pdf` ya implementa `Document` (`AddPage`, `AddHeader1..3`, `AddText`, `AddSpace`, `AddSeparator`, `AddTable`, `OutputTo(w io.Writer)`), `webtyp/json` provee el codec sin `reflect` sobre `definitionc`, y `webtyp/js` (`v0.1.6`) ya provee `js.WebWorkerHandler` y `js.ServeWorker`.
- Decisión: **extender** `webtyp/pdf` añadiendo `definition.go` (`Wire: true`), `render_json.go` y `worker.go`; reutilizar `webtyp/json` y `webtyp/js` sin duplicar protocolo.

## Design gate (api-design)

1. **Prior art:**
   - [`pdfmake`](https://pdfmake.github.io/docs/0.1/document-definition-object/): definición declarativa de documento como árbol JSON (`content: [{text, style}, {table: {widths, body}}]`) ejecutada en Web Worker.
   - [`Typst`](https://typst.app/docs/) / [`WeasyPrint`](https://doc.courtbouillon.org/weasyprint/stable/): entrada declarativa desacoplada del motor de renderizado binario.
   - **Por qué diferimos:** en `webtyp` la especificación JSON se declara como `model.Definition{Wire: true}` en Go para tener tipado fuerte en Go, codec cero-reflexión (`webtyp/json`) en TinyGo WASM y generación automática de esquema para el cliente JS.
2. **Novice-name test:**
   - `pdf.DocumentSpec` / `pdf.BlockSpec` / `pdf.TableRowSpec` (generados por `definitionc` desde `definition.go`) — sustantivos concretos del documento.
   - `pdf.RenderJSON(specJSON []byte, tf Typeface, opts ...Option) ([]byte, error)` — verbo + formato + entrada + bytes PDF.
   - `pdf.NewWorkerHandler(tf Typeface, opts ...Option) js.WebWorkerHandler` — constructor estándar del ecosistema.
   - `ErrInvalidSpec`, `ErrUnknownBlockKind` (`fmt.Err`).
3. **Complexity ledger:**
   - Conceptos nuevos: `+1` (`DocumentSpec` JSON para invocar `pdf` desde JS/Worker) / `−0`.
   - Archivos a tocar por app: `+1` (`web/workers/pdf/main.go` de 10 líneas si la app genera PDFs) / `−0`.
   - Formas de hacer lo mismo: `+0` (el API fluida `Document` sigue siendo el motor interno; `RenderJSON` delega 100 % en ella).
4. **Where it belongs:** en `webtyp/pdf`. Recibe `Typeface` y `opts ...Option` (`WithFiles(...)`) por inyección, sin acoplar `pdf` a `disk` ni `fetch` (**api-harness** regla 9).
5. **What it deletes:** ninguna función pública existente; elimina la necesidad de compilar la lógica de armado de PDFs dentro de un `browser.wasm` monolítico.

## APIs used

| Symbol | Exact signature | Tag | File |
|---|---|---|---|
| `pdf.NewDocument` | `func NewDocument(t Typeface, opts ...Option) *Document` | local | `document.go:128` |
| `Document.OutputTo` | `func (d *Document) OutputTo(w io.Writer) error` | local | `document.go:287` |
| `Document.AddHeader1` | `func (d *Document) AddHeader1(text string) *Document` | local | `document.go:306` |
| `Document.AddHeader2` | `func (d *Document) AddHeader2(text string) *Document` | local | `document.go:316` |
| `Document.AddHeader3` | `func (d *Document) AddHeader3(text string) *Document` | local | `document.go:326` |
| `Document.AddText` | `func (d *Document) AddText(text string) *TextElement` | local | `document.go:301` |
| `Document.AddSpace` | `func (d *Document) AddSpace(units float64) *Document` | local | `document.go:336` |
| `Document.AddPage` | `func (d *Document) AddPage() *Document` | local | `document.go:347` |
| `Document.AddSeparator` | `func (d *Document) AddSeparator() *Document` | local | `document.go:353` |
| `js.WebWorkerHandler` | `type WebWorkerHandler interface { OnMessage(ctx *context.Context, msg *Message) (*Message, error) }` | v0.1.6 | `webtyp.com/js/js.go:44` |
| `json.Decode` | `func Decode(data []byte, into model.Fielder) error` | v0.5.40 | `webtyp.com/json/decode.go` |

If a signature in the published tag differs from this table, stop and name the symbol in the PR; never adapt it by guessing.

## Etapas

### Etapa 1 — Diagrama y pruebas en rojo (TDD)
- Crear `docs/diagrams/JSON_WORKER_FLOW.md` (`flowchart TD`: JSON desde JS → `postMessage` → Worker `/pdf.wasm` → `json.Decode` → `Document` → `OutputTo(&buf)` → `Uint8Array` transferido).
- Crear `tests/render_json_test.go` y registrar en `docs/TESTS.md`:
  - `TestRenderJSON_ValidDocument`: decodifica un `DocumentSpec` con título, subtítulo, párrafo, separador y tabla; verifica cabecera `%PDF-` y `err == nil`.
  - `TestRenderJSON_InvalidJSON`: devuelve `ErrInvalidSpec`.
  - `TestRenderJSON_UnknownBlockKind`: devuelve `ErrUnknownBlockKind`.
  - `TestWorkerHandler_ReturnsPDFBytes`: invoca `NewWorkerHandler(tf).OnMessage(ctx, &js.Message{Data: specJSON})` y verifica bytes `%PDF-` sin tocar disco ni red.

### Etapa 2 — Modelos `Wire: true` y generación con `definitionc`
- Crear `definition.go` con `//go:generate definitionc` declarando `DocumentSpecModel`, `BlockSpecModel` (campos: `kind` ∈ `page|h1|h2|h3|text|space|separator|table`, `text`, `bold`, `italic`, `align`, `size`, `space_mm`, `cols`, `rows`) con `Wire: true`.
- Ejecutar `go generate ./...` para generar `definition_gen.go`. **Nunca editar `definition_gen.go` a mano.**

### Etapa 3 — `RenderJSON` y `NewWorkerHandler`
- Crear `errors.go` con `ErrInvalidSpec` y `ErrUnknownBlockKind` usando `fmt.Err`.
- Crear `render_json.go`: decodifica con `webtyp/json` (cero stdlib `encoding/json`), construye el `*Document` mediante `NewDocument(tf, opts...)`, recorre bloques usando constantes tipadas (`BlockKindPage`, `BlockKindH1`, …, sin literales sueltos), y escribe a `bytes.Buffer` vía `OutputTo`.
- Crear `worker.go`: implementa `NewWorkerHandler(tf Typeface, opts ...Option) js.WebWorkerHandler` delegando en `RenderJSON`.
- Añadir `webtyp.com/js v0.1.6` vía `go get` + `go mod tidy` (nunca editar `go.sum` a mano).

### Etapa 4 — Verificación TinyGo WASM + ejemplo de Worker
- Crear `examples/worker_pdf/main.go` (10 líneas llamando `js.ServeWorker(pdf.NewWorkerHandler(tf))`).
- Verificar compilación TinyGo WASM (`tinygo build -target wasm -opt=z -no-debug -o /tmp/pdf.wasm ./examples/worker_pdf`) y registrar tamaño en `docs/ARCHITECTURE.md`.

### Etapa 5 — Traducciones y documentación
- Ejecutar `langc sync .` y completar `lang.json` (cero claves vacías ni advertencias).
- Actualizar `README.md` (≤150 líneas) y `docs/ARCHITECTURE.md`.

## Delivery check

- `gotest` en verde.
- `langc sync .` limpio.
- `grep -rn "encoding/json" --include='*.go' .` → vacío.
- `grep -rn "TODO\|FIXME\|Deprecated" --include='*.go' .` sin hallazgos nuevos.
- Commit tras cada etapa en rama `feat/frontend-js`.

| Etapa | Qué | Estado |
|---|---|---|
| 1 | Diagrama `JSON_WORKER_FLOW.md` + pruebas TDD en rojo | ⬜ |
| 2 | `definition.go` (`Wire: true`) + `go generate ./...` | ⬜ |
| 3 | `errors.go`, `render_json.go`, `worker.go` | ⬜ |
| 4 | `examples/worker_pdf/main.go` + build TinyGo WASM | ⬜ |
| 5 | `langc sync .` + `README.md` + `docs/ARCHITECTURE.md` | ⬜ |
