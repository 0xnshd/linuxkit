package internal

// Refer
// Source: /usr/include/linux/uinput.h
// Source: /usr/include/asm-generic/ioctl.h

// uinput events
// ─────────────────────────────────────────────────────────────
//

const (
	UIDevCreate  = 0x5501
	UIDevDestroy = 0x5502
	UISetEvBit   = 0x40045564
	UISetKeyBit  = 0x40045565
	UIDevSetup   = 0x405c5503
)

// uinput struct input_id
// ─────────────────────────────────────────────────────────────
//

type InputID struct {
	Bustype uint16
	Vendor  uint16
	Product uint16
	Version uint16
}

// uinput struct uinput_setup
// ─────────────────────────────────────────────────────────────
//

type UinputSetup struct {
	ID           InputID
	Name         [80]byte
	FFEffectsMax uint32
}
