package model

import (
	"errors"
)

type State string

const (
	StateOff     State = "off"
	StateOn      State = "on"
	StateDimming State = "dimming"
	StateFault   State = "fault"
)

type CircuitView struct {
	ID       string
	Group    string
	Level    int
	State    State
	Faulted  bool
	Local    bool
	Position bool
	Applying bool
	Seq      uint64
}

type Event struct {
	Circuit   string
	Group     string
	Action    string
	State     State
	Level     int
	Position  bool
	Faulted   bool
	Local     bool
	Seq       uint64
	Timestamp int64
}

const (
	TopicCircuit  = "circuit"
	TopicAlarm    = "alarm"
	TopicRecovery = "recovery"
)

var (
	ErrNotFound         = errors.New("circuit not found")
	ErrExists           = errors.New("circuit already registered")
	ErrInvalid          = errors.New("invalid value")
	ErrFaultBlocked     = errors.New("fault not cleared")
	ErrLocalHold        = errors.New("local control active")
	ErrGateBlocked      = errors.New("group gate blocked")
	ErrDimBusy          = errors.New("dim already applying")
	ErrDimTimeout       = errors.New("dim confirm timeout")
	ErrDimRejected      = errors.New("dim confirm rejected")
	ErrPositionTimeout  = errors.New("position confirm timeout")
	ErrPositionRejected = errors.New("position confirm rejected")
	ErrNoPending        = errors.New("no pending operation")
)
