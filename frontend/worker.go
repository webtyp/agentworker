package frontend

import (
	"webtyp.com/agentworker"
	"webtyp.com/device"
	devicefrontend "webtyp.com/device/frontend"
	"webtyp.com/js"
	"webtyp.com/opfs"
)

// Serve runs the agent in this Web Worker. Call it from the Worker binary's main; it never returns. Requests are
// answered one at a time; RequestStart reports progress with js.PostToPage before its reply. When the module's OPFS
// directory cannot be opened, every request is answered with that error.
func Serve(s agentworker.Setup) {
	fs, err := opfs.Open(s.Dir)
	if err != nil {
		js.ServeWorkerError(err)
	}
	js.ServeWorker(agentworker.NewHandler(s, agentworker.Platform{
		Files:  fs,
		Detect: devicefrontend.Detect,
		Bench:  func() device.Rate { return devicefrontend.Bench(benchKernel(), agentworker.BenchBudgetMs) },
		Post: func(e agentworker.Event) {
			if data, err := e.Encode(); err == nil {
				js.PostToPage(&js.Message{Data: data})
			}
		},
	}))
}
