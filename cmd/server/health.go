package main

import (
	"encoding/json"
	"net/http"
)

type healthReport struct {
	Version     string `json:"version"`
	Circuits    int    `json:"circuits"`
	Records     int    `json:"records"`
	OpenHandles int    `json:"open_handles"`
	Alarms      int    `json:"alarms"`
	LeakArmed   int    `json:"leak_armed"`
	Topics      int    `json:"topics"`
}

func (a *App) health() healthReport {
	return healthReport{
		Version:     VersionString(),
		Circuits:    len(a.lights.Circuits()),
		Records:     a.recorder.Count(),
		OpenHandles: a.recorder.OpenHandles(),
		Alarms:      a.alarms.Count(),
		LeakArmed:   a.protect.Count(),
		Topics:      len(a.bus.Topics()),
	}
}

func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.health())
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
