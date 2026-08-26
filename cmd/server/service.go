package main

import (
	"log"
	"os"
	"path/filepath"
	"time"

	"streetlighting/internal/alarm"
	"streetlighting/internal/config"
	"streetlighting/internal/dim"
	"streetlighting/internal/event"
	"streetlighting/internal/fault"
	"streetlighting/internal/group"
	"streetlighting/internal/leak"
	"streetlighting/internal/light"
	"streetlighting/internal/model"
	"streetlighting/internal/record"
)

type breaker struct{}

func (breaker) Trip(id string) error {
	return nil
}

func (breaker) Close(id string) error {
	return nil
}

type fieldDim struct{}

func (fieldDim) SetLevel(group string, level int) error {
	return nil
}

type alarmDispatch struct {
	recorder *record.Recorder
	hub      *hub
}

func (d *alarmDispatch) Dispatch(ev alarm.Event) {
	_ = d.recorder.Append(record.Entry{
		Timestamp: ev.Timestamp,
		SourceID:  "alarm",
		Kind:      ev.Kind,
		Detail:    ev.Circuit,
	})
	d.hub.broadcast(ev)
}

type App struct {
	cfg      config.Config
	bus      *event.Bus
	gate     *event.Gate
	policy   *group.Policy
	recorder *record.Recorder
	lights   *light.Service
	protect  *leak.Protect
	detector *fault.Detector
	alarms   *alarm.Manager
	dimmer   *dim.Controller
	hub      *hub
	metrics  *metrics
	cooldown *fault.Cooldown
}

func buildService(cfg config.Config) *App {
	bus := event.New()
	gate := event.NewGate(4)
	policy := group.NewPolicy()
	recorder := record.NewRecorder(cfg.RecordDir)
	hub := newHub()
	fanout := alarm.NewFanout()
	dispatch := &alarmDispatch{recorder: recorder, hub: hub}
	fanout.Add(dispatch.Dispatch)
	alarms := alarm.NewManager(fanout)
	dimmer := dim.New(fieldDim{})
	lights := light.NewService(light.Dependencies{
		Switch:   breaker{},
		Gate:     policy,
		Dim:      dimmer,
		Recorder: recorder,
		Bus:      bus,
	})
	lights.SetTimeout(cfg.Timeout())
	protect := leak.New(lights, alarms)
	detector := fault.NewDetector(lights)
	app := &App{
		cfg:      cfg,
		bus:      bus,
		gate:     gate,
		policy:   policy,
		recorder: recorder,
		lights:   lights,
		protect:  protect,
		detector: detector,
		alarms:   alarms,
		dimmer:   dimmer,
		hub:      hub,
		metrics:  newMetrics(),
		cooldown: fault.NewCooldown(10 * time.Second),
	}
	seed(app)
	return app
}

func seed(app *App) {
	circuits := []model.CircuitView{
		{ID: "L01", Group: "G1", Level: 100},
		{ID: "L02", Group: "G1", Level: 100},
		{ID: "L03", Group: "G2", Level: 100},
		{ID: "L04", Group: "G2", Level: 100},
	}
	for _, circuit := range circuits {
		if err := app.lights.Register(circuit); err != nil {
			log.Printf("register %s failed: %v", circuit.ID, err)
			continue
		}
		app.protect.Arm(circuit.ID)
	}
	_ = app.lights.Restore(app.lights.Circuits())
	if err := os.MkdirAll(app.cfg.RecordDir, 0755); err != nil {
		log.Printf("record dir create failed: %v", err)
	}
}

var circuitHandler event.Handler

func (a *App) consumeEvents() {
	circuitHandler = func(topic string, payload any) {
		ev, ok := payload.(model.Event)
		if !ok {
			return
		}
		a.hub.broadcast(ev)
		a.bus.PublishBounded(model.TopicAlarm, ev, a.gate)
		severity := alarm.SeverityInfo
		switch ev.Action {
		case "fault", "leak", "power_cut", "power_off":
			severity = alarm.SeverityCritical
		case "dim_timeout", "local", "recovery":
			severity = alarm.SeverityWarning
		}
		if !a.alarms.Deduped(ev.Action, ev.Circuit, 5*time.Second) {
			a.alarms.Evaluate(ev.Action, ev.Circuit, severity)
		}
	}
	a.bus.Subscribe(model.TopicCircuit, circuitHandler)
	a.bus.Subscribe(model.TopicRecovery, func(topic string, payload any) {
		views, ok := payload.([]model.CircuitView)
		if !ok {
			return
		}
		a.hub.broadcast(views)
	})
}

func (a *App) resetEvents() {
	if circuitHandler != nil {
		a.bus.Unsubscribe(model.TopicCircuit, circuitHandler)
	}
	a.consumeEvents()
}

func (a *App) circuitIDs() []string {
	views := a.lights.Circuits()
	ids := make([]string, 0, len(views))
	for _, view := range views {
		ids = append(ids, view.ID)
	}
	return ids
}

func (a *App) schedule() {
	ticker := time.NewTicker(5 * time.Second)
	for range ticker.C {
		ids := a.circuitIDs()
		probeIDs := make([]string, 0, len(ids))
		for _, id := range ids {
			if a.cooldown.Allow(id) {
				probeIDs = append(probeIDs, id)
			}
		}
		a.detector.Probe(probeIDs, func(id string) bool {
			view, ok := a.lights.State(id)
			return ok && view.State != model.StateFault && !view.Faulted
		})
		_ = a.policy.Reconcile(a.lightsState)
		plan := a.lights.ScenarioPlan(light.Scenario{DuskHour: 19, DawnHour: 6, NightLevel: 60}, time.Now().Hour())
		_ = a.lights.ApplyPlan(plan)
		_ = a.recorder.Checksum()
		a.recorder.Prune(500)
	}
}

func (a *App) lightsState(id string) (model.CircuitView, bool) {
	return a.lights.State(id)
}

func (a *App) consolePath() string {
	return filepath.Join(a.cfg.WebDir, "console.html")
}
