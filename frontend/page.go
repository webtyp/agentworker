// Package frontend is agentworker in the browser: Serve runs the agent inside its Web Worker, Start talks to it from
// the page. The agent itself (core, protocol) is the root, shared and tested natively.
package frontend

import (
	"webtyp.com/agentworker"
	devicefrontend "webtyp.com/device/frontend"
	"webtyp.com/fmt"
	"webtyp.com/js"
)

const errPlainRequired = "agentworker: Scripts.Plain is required"

// Client is the page's handle on a started assistant. Its answers arrive as events.
type Client struct{ w *js.Worker }

// Start wakes the assistant. Call it from the click that wakes it (a user gesture): it asks the
// browser to persist storage first (D-PWA-9), picks the SIMD script when the browser supports
// SIMD and one exists, starts the Worker and sends RequestStart. onEvent receives every event,
// progress included, on the page's goroutine. Call it from a goroutine: it blocks on promises.
func Start(s agentworker.Scripts, onEvent func(agentworker.Event)) (*Client, error) {
	if s.Plain == "" {
		return nil, fmt.Err(errPlainRequired)
	}
	persisted, _ := devicefrontend.Persist()
	p, _ := devicefrontend.Detect()
	script := s.Plain
	if p.SIMD && s.SIMD != "" {
		script = s.SIMD
	}
	c := &Client{w: js.NewWorker(script, func(msg *js.Message, err error) {
		if err != nil {
			onEvent(agentworker.Event{Kind: agentworker.EventFailed, Text: err.Error()})
			return
		}
		e, err := agentworker.DecodeEvent(msg.Data)
		if err != nil {
			onEvent(agentworker.Event{Kind: agentworker.EventFailed, Text: err.Error()})
			return
		}
		onEvent(e)
	})}
	c.post(agentworker.Request{Kind: agentworker.RequestStart, Persisted: persisted})
	return c, nil
}

// Run sends a message from the person; the answer arrives as EventReply.
func (c *Client) Run(sessionID, text string) {
	c.post(agentworker.Request{Kind: agentworker.RequestRun, SessionID: sessionID, Text: text})
}

// Confirm runs the calls waiting in EventReply.Pending.
func (c *Client) Confirm(sessionID string) {
	c.post(agentworker.Request{Kind: agentworker.RequestConfirm, SessionID: sessionID})
}

// Decline cancels them.
func (c *Client) Decline(sessionID string) {
	c.post(agentworker.Request{Kind: agentworker.RequestDecline, SessionID: sessionID})
}

// Stop terminates the Worker.
func (c *Client) Stop() { c.w.Terminate() }

func (c *Client) post(r agentworker.Request) {
	data, _ := r.Encode() // a agentworker.Request always encodes
	c.w.Post(&js.Message{Data: data})
}
