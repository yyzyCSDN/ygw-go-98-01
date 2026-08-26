package main

import (
	"log"

	"streetlighting/internal/model"
)

func (a *App) selfCheck() []string {
	ids := a.circuitIDs()
	faulted := a.detector.Probe(ids, func(id string) bool {
		view, ok := a.lights.State(id)
		return ok && view.State != model.StateFault
	})
	if len(faulted) > 0 {
		log.Printf("selfcheck found faulted circuits: %v", faulted)
	}
	return faulted
}
