// Package internal
package internal

import (
	"errors"

	"github.com/0xnshd/serror"
)

// Errors
// ─────────────────────────────────────────────────────────────

var ErrOpenFD = errors.New("failed to open file descriptor")

// Warnings
// ─────────────────────────────────────────────────────────────

var WarnFailCloseFD = "failed to close file descriptor"

// Traits
// ─────────────────────────────────────────────────────────────

var (
	TraitIoctl = serror.ErrorTrait{Code: 2, Trait: "ioctl"}
	TraitUnix  = serror.ErrorTrait{Code: 1, Trait: "unix"}
)
