package pdf

import (
	"webtyp.com/context"
	"webtyp.com/files"
	"webtyp.com/js"
)

type workerHandler struct {
	tf    Typeface
	store files.ReadWriter
	opts  []Option
}

// NewWorkerHandler returns a js.WebWorkerHandler that renders incoming DocumentSpec JSON
// messages into PDF bytes. Register it with js.ServeWorker inside a lazy WASM Worker
// (e.g. web/workers/pdf/main.go).
func NewWorkerHandler(tf Typeface, store files.ReadWriter, opts ...Option) js.WebWorkerHandler {
	return &workerHandler{tf: tf, store: store, opts: opts}
}

func (h *workerHandler) OnMessage(_ *context.Context, msg *js.Message) (*js.Message, error) {
	if msg == nil {
		return nil, ErrInvalidSpec
	}
	out, err := RenderJSON(msg.Data, h.tf, h.store, h.opts...)
	if err != nil {
		return nil, err
	}
	return &js.Message{Data: out}, nil
}
