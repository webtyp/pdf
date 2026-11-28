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

## Lazy WASM Worker & Typed JSON Wire API (`feat/frontend-js`)

- `definition.go` declares `DocumentSpecModel`, `BlockSpecModel`, `TableColSpecModel`, `TableRowSpecModel`, and `TableCellSpecModel` with `Wire: true`; `definitionc` generates `definition_gen.go` (zero reflection via `webtyp/json`).
- `RenderJSON(specJSON []byte, tf Typeface, opts ...Option) ([]byte, error)` decodes a spec and renders `%PDF-` bytes in memory via `Document.OutputTo`.
- `NewWorkerHandler(tf Typeface, opts ...Option) js.WebWorkerHandler` bridges `RenderJSON` to `js.ServeWorker` in `webworker/main.go` (`//go:build wasm && tinygo`): every app whose build reaches `webtyp.com/pdf` gets `/pdf.wasm` + `/pdf.worker.js` from `sitec` without writing anything (`tests/webworker_build_test.go` compiles it with TinyGo).
- Measured TinyGo WASM Worker size (`tinygo build -target wasm -opt=z -no-debug`): **759 KB** raw (**287 KB** gzip), loaded lazily on demand.
