package internal

import (
	"errors"

	"github.com/0xnshd/serror"
)

// Errors
// ─────────────────────────────────────────────────────────────

var (
	ErrDevSetupFail   = errors.New("failed to setup uinput device")
	ErrDevCreateFail  = errors.New("failed to create uinput device")
	ErrDeviceUnusable = errors.New("device marked as unusable")
)

// Warnings
// ─────────────────────────────────────────────────────────────

var (
	WarnInvalidBus    = "invalid bustype provided, defaulting to USB"
	WarnDestroyFail   = "failed to destroy uinput device"
	WarnUnrecoverable = "failed to drop event buffer, device marked unusable"
)

// Traits
// ─────────────────────────────────────────────────────────────

var TraitDevice = serror.ErrorTrait{Code: 3, Trait: "device"}
