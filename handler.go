package agentworker

import (
	"webtyp.com/artifacts"
	"webtyp.com/context"
	"webtyp.com/device"
	"webtyp.com/files"
	"webtyp.com/js"
	"webtyp.com/lfm"
	"webtyp.com/llm"
	"webtyp.com/qwen"
	"webtyp.com/time"
	"webtyp.com/weights"
)

// Platform is what the Web Worker's environment gives the agent: frontend.Serve passes the browser's (the module's
// OPFS directory, the device's answers, js.PostToPage).
type Platform struct {
	Files  files.Store                    // the module's OPFS directory (Setup.Dir): artifacts and the decision cache
	Detect func() (device.Profile, error) // what this device can do
	Bench  func() device.Rate             // how fast this device runs the benchmark kernel (BenchBudgetMs)
	Post   func(Event)                    // an event for the page outside a reply: progress while starting
}

// NewHandler is the agent of s on p as the Worker's message handler: each Request is answered with its Event, one at
// a time; RequestStart reports progress through p.Post before its reply.
func NewHandler(s Setup, p Platform) js.WebWorkerHandler {
	return handler{&core{
		setup:       s,
		store:       artifacts.New(p.Files),
		files:       p.Files,
		detect:      p.Detect,
		bench:       p.Bench,
		post:        p.Post,
		now:         time.NowNano,
		manifestURL: artifacts.ManifestPath,
		newDecider: func(w *weights.Artifact, merges []byte, d DeciderSpec) (decider, error) {
			return qwen.New(qwen.Config{Weights: w, Merges: merges, Decoder: d.Decoder, DecideTemperature: d.Temperature})
		},
		newWriter: func(w *weights.Artifact, merges []byte, ws WriterSpec) (llm.Client, error) {
			return lfm.New(lfm.Config{Weights: w, Merges: merges, Decoder: ws.Decoder})
		},
	}}
}

type handler struct{ c *core }

func (h handler) OnMessage(ctx *context.Context, msg *js.Message) (*js.Message, error) {
	r, err := DecodeRequest(msg.Data)
	if err != nil {
		return nil, err
	}
	e, err := h.c.handle(ctx, r)
	if err != nil || e == nil {
		return nil, err
	}
	data, err := e.Encode()
	if err != nil {
		return nil, err
	}
	return &js.Message{Data: data}, nil
}
