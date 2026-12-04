// Package frontend is the page side of webtyp.com/pdf: it hands documents to the PDF Worker that sitec builds
// from pdf/webworker, and gets each finished PDF back.
package frontend

import (
	"webtyp.com/js"
	"webtyp.com/json"
	"webtyp.com/pdf"
)

// WorkerScript is the script sitec builds from pdf/webworker for every app that reaches webtyp.com/pdf.
const WorkerScript = "/pdf.worker.js"

// Renderer sends documents from the page to the PDF Worker and hands back each finished PDF. While one
// document is being drawn, a newer one waits and replaces any older one still waiting: typing fast never
// queues stale previews, and the last change is always drawn.
//
//	r := frontend.NewRenderer(func(doc []byte, err error) { viewer.Show(doc) })
//	r.Render(&pdf.DocumentSpec{Blocks: blocks}) // on every change
//	defer r.Close()
type Renderer struct {
	post    func(data []byte) // sends to the Worker
	stop    func()            // terminates the Worker
	done    func(doc []byte, err error)
	busy    bool
	waiting *pdf.DocumentSpec
}

// NewRenderer starts the PDF Worker. done receives every PDF, or the error the Worker returned.
func NewRenderer(done func(doc []byte, err error)) *Renderer {
	r := &Renderer{done: done}
	w := js.NewWorker(WorkerScript, r.reply)
	r.post = func(data []byte) { w.Post(&js.Message{Data: data}) }
	r.stop = w.Terminate
	return r
}

// Render asks for spec to be drawn. If a document is being drawn now, spec waits; a later Render
// replaces it before it is sent.
func (r *Renderer) Render(spec *pdf.DocumentSpec) {
	if r.busy {
		r.waiting = spec
		return
	}
	r.send(spec)
}

// Close stops the Worker. The Renderer cannot be used after it.
func (r *Renderer) Close() { r.stop() }

func (r *Renderer) send(spec *pdf.DocumentSpec) {
	var data []byte
	if err := json.Encode(spec, &data); err != nil {
		r.done(nil, err)
		return
	}
	r.busy = true
	r.post(data)
}

func (r *Renderer) reply(msg *js.Message, err error) {
	r.busy = false
	if next := r.waiting; next != nil {
		r.waiting = nil
		r.send(next)
	}
	if err != nil {
		r.done(nil, err)
		return
	}
	r.done(msg.Data, nil)
}
