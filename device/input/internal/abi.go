// Package internal
package internal

import "golang.org/x/sys/unix"

// Refer
// Source: linux/input-event-codes.h
// Source: linux/input.h

// Event  types
// ─────────────────────────────────────────────────────────────
//

const (
	EvSyn      = 0x00
	EvKey      = 0x01
	EvRel      = 0x02
	EvAbs      = 0x03
	EvMsc      = 0x04
	EvSw       = 0x05
	EvLed      = 0x11
	EvSnd      = 0x12
	EvRep      = 0x14
	EvFf       = 0x15
	EvPwr      = 0x16
	EvFfStatus = 0x17
	EvMax      = 0x1f
	EcCnt      = EvMax + 1
)

// Synchronization Events
// ─────────────────────────────────────────────────────────────
//

const (
	SynReport   = 0
	SynConfig   = 1
	SynMtReport = 2
	SynDropped  = 3
	SynMax      = 0xf
	SynCnt      = SynMax + 1
)

// struc input_event
// ─────────────────────────────────────────────────────────────
//

type InputEvent struct {
	Time  unix.Timeval
	Type  uint16
	Code  uint16
	Value int32
}
