# ARCHITECTURE — Ecosistema TinyPDF

```
                   +------------------------+
                   |   github.com/webtyp  |
                   |      (color, font)     |
                   +-----------+------------+
                               |
                               v
                   +------------------------+
                   |   github.com/webtyp  |
                   |         (pdf)          |
                   +-----------+------------+
                               ^
                               | import (usa pdf.Canvas)
                               |
                   +------------------------+
                   |   github.com/webtyp  |
                   |        (chart)         |
                   +------------------------+
```

La flecha va de `chart` hacia `pdf`, no al revés: `pdf` declara e implementa `Canvas`
(`canvas.go`, con `var _ Canvas = (*Document)(nil)` como guardia de compilación) sin
saber que `chart` existe. `chart` importa `pdf` y construye sus gráficos sobre
`pdf.Canvas`. `pdf` nunca importa `chart` — de hacerlo, crearía un ciclo.

## Principios de Diseño

1. **Identidad Tipográfica Única:** La identidad tipográfica la posee y gestiona `webtyp/font`. Este módulo únicamente consume y activa esas tipografías, garantizando consistencia completa entre Web y PDF.
2. **Modularidad y Responsabilidades Separadas:** El motor de PDF se enfoca exclusivamente en la maquetación y generación del documento (`Document` y `TableBuilder`). Los gráficos se delegan al módulo externo `webtyp/chart`.
3. **Superficie de Dibujo Abierta (`Canvas`):** Para permitir extensiones gráficas sin acoplar dependencias pesadas, `Document` expone e implementa un contrato `Canvas` limpio y tipado para que utilidades externas puedan dibujar de forma controlada.
4. **Cero Residuos de Formatos Heredados:** Se han depurado por completo los cargadores de fuentes Type1/AFM obsoletos, maximizando la eficiencia de compilación WebAssembly (WASM).
5. **One way to draw (`Block` and `Document.Draw`):** `pdf.Text`, `pdf.Image` and `pdf.Table` implement `Block` and only build; `Document.Draw(Block)` is the single verb that places content in the page flow, while headers, spaces, separators and pages still draw at once.

## Sin etiquetas de plataforma (BUILD_DESTINATIONS D25, P20)

El mismo código corre en el servidor y en el Worker (TinyGo): dónde se leen fuentes e imágenes y dónde se escribe la
salida es siempre un argumento (`LoadDeclared(d, from)`, `NewDocument(tf, store)`), nunca una elección por plataforma.
`fpdf` tiene una sola implementación de compresión (zlib), cifrado y adjuntos; GIF y `gob` se borraron (nadie los usaba
y GIF no se soportará). La única etiqueta es la de `webworker/main.go`, que elige el compilador.

## Lazy WASM Worker & Typed JSON Wire API (`feat/frontend-js`)

- `definition.go` declares `DocumentSpecModel`, `BlockSpecModel`, `TableColSpecModel`, `TableRowSpecModel`, and `TableCellSpecModel` with `Wire: true`; `definitionc` generates `definition_gen.go` (zero reflection via `webtyp/json`).
- `RenderJSON(specJSON []byte, tf Typeface, store files.ReadWriter, opts ...Option) ([]byte, error)` decodes a spec and renders `%PDF-` bytes in memory via `Document.OutputTo`.
- `NewWorkerHandler(tf Typeface, store files.ReadWriter, opts ...Option) js.WebWorkerHandler` bridges `RenderJSON` to `js.ServeWorker` in `webworker/main.go` (`//go:build wasm && tinygo`): every app whose build reaches a package of the `webtyp.com/pdf` module (`pdf/frontend` is enough) gets `/pdf.wasm` + `/pdf.worker.js` from `sitec` without writing anything (`tests/browser/` builds it with TinyGo and runs the engine conformance suite against it in Chrome).
- Measured TinyGo WASM Worker size (`tinygo build -target wasm -opt=z -no-debug`): **759 KB** raw (**287 KB** gzip), loaded lazily on demand.

## Fotos y logo en el Worker (`image_grid`, `header_image`)

Flujo: la página escribe cada imagen en la carpeta OPFS `ImagesFolder` → el documento la nombra por ruta
(`image_grid.images[].path`, `header_image`) → el Worker abre esa carpeta y la pasa a `NewWorkerHandler` →
`RegisterImage` la lee → el PDF vuelve a la página por `frontend.Renderer` (`pdf/frontend`, solo navegador: la raíz no importa `syscall/js` para él).

Decisiones:
- **Imágenes por ruta, nunca bytes en el JSON**: `webtyp/json` escribe un `Blob` como texto escapado (no base64) y
  cada vista previa reenviaría megabytes; la ruta viaja en bytes y la imagen se escribe una vez.
- **El más nuevo gana** (`Renderer`): un documento en el Worker a la vez; mientras dibuja, el último pedido
  reemplaza a los que esperan. Escribir rápido no encola vistas viejas.
- **Grilla**: `columns` la elige quien arma el documento; cada imagen mide el ancho de su columna menos 2 mm; una
  fila que no cabe pasa entera a la hoja siguiente.
- **Encabezado**: logo a la izquierda, texto izquierdo a su lado, texto derecho alineado a la derecha; el encabezado
  crece a la altura del logo. `footer_center`: una línea centrada en cada hoja.
