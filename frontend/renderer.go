// Package frontend is the browser side of webtyp.com/pdf: it implements document.Engine by handing
// documents to the PDF Web Worker that sitec builds from pdf/webworker, and returning each finished PDF.
package frontend

import (
	"webtyp.com/document"
	"webtyp.com/js"
	"webtyp.com/json"
)

// WorkerScript is the script sitec builds from pdf/webworker for every app that reaches the webtyp.com/pdf module
// (importing this package is enough).
const WorkerScript = "/pdf.worker.js"

// Engine is the browser document.Engine backed by the PDF Web Worker. While one document is being drawn,
// a newer Render call waits and replaces any older waiting one so fast edits never queue stale previews.
// When the Worker answers with an error (it could not start, it crashed, it could not draw the document) that
// error reaches the caller, the Worker is stopped, and the next document goes to a new one.
type Engine struct {
	start   func(onReply func(*js.Message, error)) (post func([]byte), stop func())
	post    func(data []byte)
	stop    func()
	busy    bool
	active  func(document.Rendered, error)
	waiting *document.Doc
	waitCb  func(document.Rendered, error)
}

// NewEngine returns a browser document.Engine that starts the PDF Web Worker lazily on the first Render.
func NewEngine() *Engine {
	return &Engine{start: startWorker}
}

func startWorker(onReply func(*js.Message, error)) (func([]byte), func()) {
	w := js.NewWorker(WorkerScript, onReply)
	return func(data []byte) { w.Post(&js.Message{Data: data}) }, w.Terminate
}

// Supports reports true for FixedCopy documents on Letter or A4 paper.
func (e *Engine) Supports(keeps document.Retention, paper document.Paper) bool {
	return keeps == document.FixedCopy && (paper == document.Letter || paper == document.A4)
}

// Render sends doc to the PDF Web Worker and invokes done with the finished PDF or the Worker's error.
func (e *Engine) Render(doc *document.Doc, done func(document.Rendered, error)) {
	if doc == nil {
		done(document.Rendered{}, document.ErrInvalidDoc)
		return
	}
	if e.busy {
		e.waiting = doc
		e.waitCb = done
		return
	}
	e.send(doc, done)
}

// Close stops the PDF Web Worker if it was started.
func (e *Engine) Close() {
	if e.stop != nil {
		e.stop()
	}
	e.stop = nil
	e.post = nil
}

func (e *Engine) send(doc *document.Doc, done func(document.Rendered, error)) {
	var data []byte
	if err := json.Encode(doc, &data); err != nil {
		done(document.Rendered{}, err)
		return
	}
	if e.post == nil {
		e.post, e.stop = e.start(e.reply)
	}
	e.busy = true
	e.active = done
	e.post(data)
}

func (e *Engine) reply(msg *js.Message, err error) {
	done := e.active
	e.active = nil
	e.busy = false
	if err != nil {
		e.Close()
	}
	if next := e.waiting; next != nil {
		nextCb := e.waitCb
		e.waiting = nil
		e.waitCb = nil
		e.send(next, nextCb)
	}
	if done == nil {
		return
	}
	if err != nil {
		done(document.Rendered{}, err)
		return
	}
	done(document.Rendered{Format: document.FormatPDF, Bytes: msg.Data}, nil)
}
