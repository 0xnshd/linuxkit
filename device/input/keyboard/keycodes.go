// Package keyboard
package keyboard

// Refer
// Source: linux/input-event-codes.h

// Keycodes for keyboard
// ─────────────────────────────────────────────────────────────
//

const (
	// ─── Control ───────────────────────────────────────────────
	KeyEscape    = 1
	KeyBackspace = 14
	KeyTab       = 15
	KeyEnter     = 28
	KeySpace     = 57
	KeyCapsLock  = 58

	// ─── Numbers (row, left to right) ──────────────────────────
	Key1 = 2
	Key2 = 3
	Key3 = 4
	Key4 = 5
	Key5 = 6
	Key6 = 7
	Key7 = 8
	Key8 = 9
	Key9 = 10
	Key0 = 11

	// ─── Symbols (top row) ─────────────────────────────────────
	KeyMinus = 12
	KeyEqual = 13

	// ─── Letters — top row (QWERTY) ────────────────────────────
	KeyQ = 16
	KeyW = 17
	KeyE = 18
	KeyR = 19
	KeyT = 20
	KeyY = 21
	KeyU = 22
	KeyI = 23
	KeyO = 24
	KeyP = 25

	// ─── Symbols (top row, right side) ─────────────────────────
	KeyLeftBrace  = 26
	KeyRightBrace = 27

	// ─── Letters — home row ────────────────────────────────────
	KeyA = 30
	KeyS = 31
	KeyD = 32
	KeyF = 33
	KeyG = 34
	KeyH = 35
	KeyJ = 36
	KeyK = 37
	KeyL = 38

	// ─── Symbols (home row, right side) ────────────────────────
	KeySemicolon  = 39
	KeyApostrophe = 40
	KeyGrave      = 41
	KeyBackslash  = 43

	// ─── Letters — bottom row ──────────────────────────────────
	KeyZ = 44
	KeyX = 45
	KeyC = 46
	KeyV = 47
	KeyB = 48
	KeyN = 49
	KeyM = 50

	// ─── Symbols (bottom row, right side) ──────────────────────
	KeyComma = 51
	KeyDot   = 52
	KeySlash = 53

	// ─── Modifiers ─────────────────────────────────────────────
	KeyLeftShift  = 42
	KeyRightShift = 54
	KeyLeftCtrl   = 29
	KeyRightCtrl  = 97
	KeyLeftAlt    = 56
	KeyRightAlt   = 100

	// Aliases (generic, map to left variants)
	KeyShift = KeyLeftShift
	KeyCtrl  = KeyLeftCtrl
	KeyAlt   = KeyLeftAlt
	KeyMeta  = 125 // KEY_LEFTMETA

	// ─── Lock Keys ─────────────────────────────────────────────
	KeyNumLock    = 69
	KeyScrollLock = 70

	// ─── Function Keys ─────────────────────────────────────────
	// F1–F10 are contiguous 59–68; F11, F12 jump to 87–88.
	KeyF1  = 59
	KeyF2  = 60
	KeyF3  = 61
	KeyF4  = 62
	KeyF5  = 63
	KeyF6  = 64
	KeyF7  = 65
	KeyF8  = 66
	KeyF9  = 67
	KeyF10 = 68
	KeyF11 = 87
	KeyF12 = 88

	// ─── Navigation ────────────────────────────────────────────
	KeyHome     = 102
	KeyUp       = 103
	KeyPageUp   = 104
	KeyLeft     = 105
	KeyRight    = 106
	KeyEnd      = 107
	KeyDown     = 108
	KeyPageDown = 109
	KeyInsert   = 110
	KeyDelete   = 111

	// ─── Media ─────────────────────────────────────────────────
	KeyMute       = 113
	KeyVolumeDown = 114
	KeyVolumeUp   = 115
	KeyNext       = 163
	KeyPlayPause  = 164
	KeyPrev       = 165
)

// ──────────────────────────────────────────────────────────────────────────────────────────────

// Refer
// Source: https://github.com/torvalds/linux/blob/master/Documentation/input/event-codes.rst#ev_key

// Keyvalues for keyboard
// ─────────────────────────────────────────────────────────────
//

const (
	KeyReleased int32 = 0
	KeyPressed  int32 = 1
	KeyRepeat   int32 = 2
)

// Utility Keygroups
// ─────────────────────────────────────────────────────────────
//

var (
	GroupLetters = []int{
		KeyQ, KeyW, KeyE, KeyR, KeyT, KeyY, KeyU, KeyI, KeyO, KeyP,
		KeyA, KeyS, KeyD, KeyF, KeyG, KeyH, KeyJ, KeyK, KeyL,
		KeyZ, KeyX, KeyC, KeyV, KeyB, KeyN, KeyM,
	}

	GroupNumbers = []int{
		Key1, Key2, Key3, Key4, Key5, Key6, Key7, Key8, Key9, Key0,
	}

	GroupFunction = []int{
		KeyF1, KeyF2, KeyF3, KeyF4, KeyF5, KeyF6,
		KeyF7, KeyF8, KeyF9, KeyF10, KeyF11, KeyF12,
	}

	GroupModifiers = []int{
		KeyLeftShift, KeyRightShift,
		KeyLeftCtrl, KeyRightCtrl,
		KeyLeftAlt, KeyRightAlt,
		KeyMeta,
	}
	GroupArrows = []int{
		KeyUp, KeyDown, KeyLeft, KeyRight,
	}

	GroupMedia = []int{
		KeyMute, KeyVolumeDown, KeyVolumeUp, KeyNext, KeyPlayPause, KeyPrev,
	}
)
