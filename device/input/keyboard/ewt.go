package keyboard

import (
	"errors"

	"github.com/0xnshd/serror"
)

// Errors
// ─────────────────────────────────────────────────────────────

var (
	ErrKeyNotEnabled    = errors.New("key is not enabled")
	ErrKeyBitEnableFail = errors.New("failed to enable key capability for device")
	ErrSynBitEnableFail = errors.New("failed to enable sync capability for keycode")
)

// Warnings
// ─────────────────────────────────────────────────────────────

const (
	WarnKeyError      = "key is in error state, skipping"
	WarnKeyDown       = "key is already held down, skipping — possible bad state"
	WarnKeyUp         = "key is already released, skipping"
	WarnKeyEnableFail = "failed to enable keycode on uinput device"
)

// Traits
// ─────────────────────────────────────────────────────────────

var TraitKeyboard = serror.ErrorTrait{Code: 4, Trait: "keyboard"}
