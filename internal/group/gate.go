package group

import (
	"streetlighting/internal/model"
)

type LiveFunc func(id string) (model.CircuitView, bool)

type Gate interface {
	Register(c model.CircuitView)
	NoteState(id string, st model.State, live LiveFunc)
	NoteLocal(id string, local bool)
	NoteFault(id string, faulted bool)
	NoteDim(group string, applying bool)
	NoteCommand(group string, cmd string)
	NoteEvent(ev model.Event)
	IsCommand(group string, cmd string) bool
	CanPowerOn(group string, live LiveFunc) bool
	CanRestore(group string, live LiveFunc) bool
	CanDim(group string, live LiveFunc) bool
	RefreshAll(live LiveFunc)
}
