# JSON to PDF Web Worker Flow

How a JS frontend invokes `webtyp/pdf` inside a lazy TinyGo WASM Web Worker (`/pdf.wasm`) without blocking the main thread.

```mermaid
flowchart TD
    JS["Frontend JS (DocumentSpec JSON)"] -->|postMessage| Worker["/pdf.worker.js + /pdf.wasm"]
    Worker -->|js.ServeWorker| Handler["pdf.NewWorkerHandler(tf, images, opts...)"]
    Handler --> Decode["json.Decode(specJSON, &DocumentSpec)"]
    Decode -->|malformed JSON| ErrSpec["ErrInvalidSpec"]
    Decode -->|valid| Walk["Walk DocumentSpec.Blocks"]
    Walk -->|unknown kind| ErrKind["ErrUnknownBlockKind"]
    Walk -->|page/h1..h3/text/space/separator/table| Doc["pdf.Document (fpdf)"]
    Doc --> Output["Document.OutputTo(&buf)"]
    Output -->|Uint8Array transferred| JS
```

1. Frontend JS builds a JSON payload matching `DocumentSpecModel` and posts it to the lazy Worker (`/pdf.worker.js`).
2. `js.ServeWorker` delivers `&js.Message{Data: specJSON}` to `pdf.NewWorkerHandler`.
3. `RenderJSON` decodes via `webtyp/json` (zero reflection), rejecting malformed JSON with `ErrInvalidSpec`.
4. Each `BlockSpec` dispatches to the flow-first `Document` methods, rejecting unknown kinds with `ErrUnknownBlockKind`.
5. `Document.OutputTo` writes `%PDF-...` bytes into memory and `js.ServeWorker` transfers the `Uint8Array` back to the page.
