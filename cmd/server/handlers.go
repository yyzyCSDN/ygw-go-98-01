package main

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"streetlighting/internal/dim"
	"streetlighting/internal/leak"
	"streetlighting/internal/model"
)

type statusPayload struct {
	Version     string              `json:"version"`
	Circuits    []model.CircuitView `json:"circuits"`
	Groups      map[string][]string `json:"groups"`
	Alarms      int                 `json:"alarms"`
	Records     int                 `json:"records"`
	Checksum    uint64              `json:"checksum"`
	Tripped     []string            `json:"tripped"`
	LeakHistory []leak.TripRecord   `json:"leak_history"`
	LeakStates  map[string]string   `json:"leak_states"`
	FaultIDs    []string            `json:"fault_ids"`
	Persisted   []model.CircuitView `json:"persisted"`
	Metrics     map[string]int      `json:"metrics"`
}

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", a.handleIndex)
	mux.HandleFunc("GET /healthz", a.handleHealth)
	mux.HandleFunc("GET /api/status", a.handleStatus)
	mux.HandleFunc("GET /api/records", a.handleRecords)
	mux.HandleFunc("GET /api/alarms", a.handleAlarms)
	mux.HandleFunc("GET /api/groups", a.handleGroups)
	mux.HandleFunc("GET /api/telemetry", a.handleTelemetry)
	mux.HandleFunc("GET /api/metrics", a.handleMetrics)
	mux.HandleFunc("GET /ws/console", a.handleStream)
	mux.HandleFunc("POST /api/groups/{group}/on", a.handleGroupOn)
	mux.HandleFunc("POST /api/groups/{group}/off", a.handleGroupOff)
	mux.HandleFunc("POST /api/groups/{group}/dim", a.handleGroupDim)
	mux.HandleFunc("POST /api/lights/{id}/on", a.handlePowerOn)
	mux.HandleFunc("POST /api/lights/{id}/off", a.handlePowerOff)
	mux.HandleFunc("POST /api/lights/{id}/cut", a.handlePowerCut)
	mux.HandleFunc("POST /api/lights/{id}/restore", a.handleRestore)
	mux.HandleFunc("POST /api/lights/{id}/dim", a.handleDim)
	mux.HandleFunc("POST /api/lights/{id}/confirm-level", a.handleConfirmLevel)
	mux.HandleFunc("POST /api/lights/{id}/confirm-position", a.handleConfirmPosition)
	mux.HandleFunc("POST /api/lights/{id}/fault", a.handleMarkFault)
	mux.HandleFunc("POST /api/lights/{id}/clear-fault", a.handleClearFault)
	mux.HandleFunc("POST /api/lights/{id}/local", a.handleLocal)
	mux.HandleFunc("POST /api/recover", a.handleRecover)
	mux.HandleFunc("POST /api/leak/{id}/trigger", a.handleLeakTrigger)
	mux.HandleFunc("POST /api/leak/{id}/evaluate", a.handleLeakEvaluate)
	mux.HandleFunc("POST /api/leak/{id}/clear", a.handleLeakClear)
	mux.HandleFunc("POST /api/reset-events", a.handleResetEvents)
	return mux
}

func (a *App) handleIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, a.consolePath())
}

func (a *App) handleStatus(w http.ResponseWriter, r *http.Request) {
	groups := make(map[string][]string)
	for _, group := range a.lights.GroupIDs() {
		groups[group] = a.policy.Members(group)
	}
	leakStates := make(map[string]string)
	for _, id := range a.circuitIDs() {
		leakStates[id] = a.protect.State(id)
	}
	writeJSON(w, http.StatusOK, statusPayload{
		Version:     VersionString(),
		Circuits:    a.lights.Circuits(),
		Groups:      groups,
		Alarms:      a.alarms.Count(),
		Records:     a.recorder.Count(),
		Checksum:    a.recorder.Checksum(),
		Tripped:     a.protect.Tripped(),
		LeakHistory: a.protect.History(),
		LeakStates:  leakStates,
		FaultIDs:    a.detector.FaultedIDs(),
		Persisted:   a.lights.Persisted(),
		Metrics:     a.metrics.snapshot(),
	})
}

func (a *App) handleRecords(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	source := r.URL.Query().Get("source")
	recent := a.recorder.Recent()
	if kind != "" {
		recent = a.recorder.ByKind(kind)
	}
	if source != "" {
		recent = a.recorder.BySource(source)
	}
	latest, hasLatest := a.recorder.Latest()
	writeJSON(w, http.StatusOK, map[string]any{
		"recent":     recent,
		"checksum":   a.recorder.Checksum(),
		"count":      a.recorder.Count(),
		"latest":     latest,
		"has_latest": hasLatest,
	})
}

func (a *App) handleAlarms(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"history":  a.alarms.History(),
		"recent":   a.alarms.Recent(50),
		"count":    a.alarms.Count(),
		"critical": a.alarms.OpenCritical(10 * time.Minute),
	})
}

func (a *App) handleGroups(w http.ResponseWriter, r *http.Request) {
	groups := make(map[string]any)
	for _, group := range a.policy.RankedGroups() {
		states := make(map[string]string)
		for _, id := range a.policy.Members(group) {
			states[id] = string(a.policy.GroupState(id))
		}
		groups[group] = map[string]any{
			"members": a.policy.Members(group),
			"health":  a.policy.GroupHealth(group, a.lightsState),
			"states":  states,
		}
	}
	writeJSON(w, http.StatusOK, groups)
}

func (a *App) handleTelemetry(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"telemetry": a.lights.Telemetry(),
		"targets":   a.dimmer.Targets(),
		"topics":    a.bus.Topics(),
	})
}

func (a *App) handleMetrics(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.metrics.snapshot())
}

func (a *App) handleGroupOn(w http.ResponseWriter, r *http.Request) {
	group := r.PathValue("group")
	a.metrics.inc("group_on")
	count, err := a.lights.DispatchOn(group)
	target, hasTarget := a.dimmer.Target(group)
	writeJSON(w, statusFor(err), map[string]any{"ok": err == nil, "count": count, "error": errorString(err), "target": target, "has_target": hasTarget})
}

func (a *App) handleGroupOff(w http.ResponseWriter, r *http.Request) {
	group := r.PathValue("group")
	a.metrics.inc("group_off")
	count, err := a.lights.DispatchOff(group)
	a.dimmer.Reset(group)
	writeJSON(w, statusFor(err), map[string]any{"ok": err == nil, "count": count, "error": errorString(err)})
}

func (a *App) handleGroupDim(w http.ResponseWriter, r *http.Request) {
	group := r.PathValue("group")
	level, err := strconv.Atoi(r.URL.Query().Get("level"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid level"})
		return
	}
	curve := dim.DefaultCurve()
	if r.URL.Query().Get("night") == "true" {
		level = curve.Night
	}
	if !a.dimmer.ValidateLevel(level, curve) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "level outside curve"})
		return
	}
	a.metrics.inc("group_dim")
	commandID := r.URL.Query().Get("cmd")
	current := a.lights.Telemetry().AvgLevel
	target := a.dimmer.RampTarget(current, level, 5)
	count, err := a.lights.DispatchDim(group, target, commandID)
	writeJSON(w, statusFor(err), map[string]any{"ok": err == nil, "count": count, "error": errorString(err)})
}

func (a *App) handleStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	sub := a.hub.subscribe()
	defer a.hub.unsubscribe(sub)
	flusher.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case payload := <-sub:
			_, _ = fmt.Fprintf(w, "data: %s\n\n", payload)
			flusher.Flush()
		}
	}
}

func (a *App) handlePowerOn(w http.ResponseWriter, r *http.Request) {
	a.metrics.inc("power_on")
	a.respond(w, a.lights.PowerOn(r.PathValue("id")))
}

func (a *App) handlePowerOff(w http.ResponseWriter, r *http.Request) {
	a.metrics.inc("power_off")
	a.respond(w, a.lights.PowerOff(r.PathValue("id")))
}

func (a *App) handlePowerCut(w http.ResponseWriter, r *http.Request) {
	a.metrics.inc("power_cut")
	a.respond(w, a.lights.PowerCut(r.PathValue("id")))
}

func (a *App) handleRestore(w http.ResponseWriter, r *http.Request) {
	a.metrics.inc("restore")
	a.respond(w, a.lights.RestorePower(r.PathValue("id")))
}

func (a *App) handleDim(w http.ResponseWriter, r *http.Request) {
	level, err := strconv.Atoi(r.URL.Query().Get("level"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid level"})
		return
	}
	curve := dim.DefaultCurve()
	if r.URL.Query().Get("night") == "true" {
		level = curve.Night
	}
	if !a.dimmer.ValidateLevel(level, curve) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "level outside curve"})
		return
	}
	commandID := r.URL.Query().Get("cmd")
	a.metrics.inc("dim")
	a.respond(w, a.lights.SetLevel(r.PathValue("id"), level, commandID))
}

func (a *App) handleConfirmLevel(w http.ResponseWriter, r *http.Request) {
	ok := r.URL.Query().Get("ok") != "false"
	a.metrics.inc("confirm_level")
	a.respond(w, a.lights.ConfirmLevel(r.PathValue("id"), ok))
}

func (a *App) handleConfirmPosition(w http.ResponseWriter, r *http.Request) {
	ok := r.URL.Query().Get("ok") != "false"
	a.metrics.inc("confirm_position")
	a.respond(w, a.lights.ConfirmPosition(r.PathValue("id"), ok))
}

func (a *App) handleMarkFault(w http.ResponseWriter, r *http.Request) {
	a.metrics.inc("mark_fault")
	a.respond(w, a.detector.MarkFault(r.PathValue("id")))
}

func (a *App) handleClearFault(w http.ResponseWriter, r *http.Request) {
	a.metrics.inc("clear_fault")
	a.respond(w, a.detector.ClearFault(r.PathValue("id")))
}

func (a *App) handleLocal(w http.ResponseWriter, r *http.Request) {
	local := r.URL.Query().Get("local") != "false"
	a.metrics.inc("local")
	a.respond(w, a.lights.SetLocal(r.PathValue("id"), local))
}

func (a *App) handleRecover(w http.ResponseWriter, r *http.Request) {
	a.metrics.inc("recover")
	a.respond(w, a.lights.Recover())
}

func (a *App) handleLeakTrigger(w http.ResponseWriter, r *http.Request) {
	a.metrics.inc("leak_trigger")
	a.respond(w, a.protect.TriggerPowerOff(r.PathValue("id")))
}

func (a *App) handleLeakEvaluate(w http.ResponseWriter, r *http.Request) {
	currentMA, err := strconv.Atoi(r.URL.Query().Get("ma"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid ma"})
		return
	}
	a.metrics.inc("leak_evaluate")
	over := a.protect.Evaluate(r.PathValue("id"), currentMA, leak.DefaultThreshold())
	if over {
		a.respond(w, a.protect.TriggerPowerOff(r.PathValue("id")))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "tripped": false})
}

func (a *App) handleLeakClear(w http.ResponseWriter, r *http.Request) {
	a.metrics.inc("leak_clear")
	a.respond(w, a.protect.Clear(r.PathValue("id")))
}

func (a *App) handleResetEvents(w http.ResponseWriter, r *http.Request) {
	a.metrics.inc("reset_events")
	a.resetEvents()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) respond(w http.ResponseWriter, err error) {
	if err != nil {
		writeJSON(w, statusFor(err), map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func statusFor(err error) int {
	if err == nil {
		return http.StatusOK
	}
	return http.StatusConflict
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
