package keyboard

import (
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"
	"unsafe"

	"github.com/0xnshd/linuxkit/device/input/internal"
	linuxinternal "github.com/0xnshd/linuxkit/internal"
	"github.com/0xnshd/serror"
	"golang.org/x/sys/unix"
)

// utility VirtualKeyboard struct for apps
// ─────────────────────────────────────────────────────────────
//

type keyStatus uint8

const (
	keyDisabled keyStatus = iota
	keyEnabled
	keyDown
	keyError
)

type VirtualKeyboard struct {
	internal.Device

	fd     int
	mu     sync.Mutex
	keys   [256]keyStatus
	errors map[int]error
	usable bool
}

func (vkb *VirtualKeyboard) FD() int {
	return vkb.fd
}

func (vkb *VirtualKeyboard) Destroy() {
	if err := unix.IoctlSetInt(vkb.fd, internal.UIDevDestroy, 0); err != nil {
		serr := serror.New(err, linuxinternal.TraitIoctl, map[string]any{"keyboard": vkb.Name})
		slog.Warn(internal.WarnDestroyFail, serror.E(serr))
	}
	if err := unix.Close(vkb.fd); err != nil {
		serr := serror.New(err, linuxinternal.TraitUnix, map[string]any{"keyboard": vkb.Name})
		slog.Warn(linuxinternal.WarnFailCloseFD, serror.E(serr))
	}
}

func (vkb *VirtualKeyboard) invalidate() {
	if err := internal.SendToDevice(vkb.fd, internal.EvSyn, internal.SynDropped, 0); err != nil {
		vkb.usable = false
		serr := serror.New(err, linuxinternal.TraitIoctl, map[string]any{"keyboard": vkb.Name, "event": "SynDropped"})
		slog.Warn(internal.WarnUnrecoverable, serror.E(serr))
	}
}

func (vkb *VirtualKeyboard) KeysTap(keys ...uint16) error {
	if !vkb.usable {
		return serror.New(internal.ErrDeviceUnusable, internal.TraitDevice, map[string]any{"keyboard": vkb.Name})
	}

	vkb.mu.Lock()
	defer vkb.mu.Unlock()

	for _, key := range keys {
		switch vkb.keys[key] {
		case keyError:
			slog.Warn(WarnKeyError, "key", key)
		case keyDown:
			slog.Warn(WarnKeyDown, "key", key)
		case keyEnabled:
			if err := internal.SendToDevice(vkb.fd, internal.EvKey, key, KeyPressed); err != nil {
				vkb.invalidate()
				serr := serror.New(err, linuxinternal.TraitIoctl, map[string]any{"keyboard": vkb.Name, "event": "KeyPressed", "key": key})
				return serr
			}
			if err := internal.SendToDevice(vkb.fd, internal.EvKey, key, KeyReleased); err != nil {
				vkb.invalidate()
				serr := serror.New(err, linuxinternal.TraitIoctl, map[string]any{"keyboard": vkb.Name, "event": "KeyReleased", "key": key})
				return serr
			}
			if err := internal.SendToDevice(vkb.fd, internal.EvSyn, internal.SynReport, 0); err != nil {
				vkb.invalidate()
				serr := serror.New(err, linuxinternal.TraitIoctl, map[string]any{"keyboard": vkb.Name, "event": "SynReport"})
				return serr
			}
		}
	}
	return nil
}

func (vkb *VirtualKeyboard) KeysDown(keys ...uint16) error {
	if !vkb.usable {
		return serror.New(internal.ErrDeviceUnusable, internal.TraitDevice, map[string]any{"keyboard": vkb.Name})
	}

	vkb.mu.Lock()
	defer vkb.mu.Unlock()

	for _, key := range keys {
		switch vkb.keys[key] {
		case keyError:
			slog.Warn(WarnKeyError, "key", key)
		case keyDown:
			slog.Warn(WarnKeyDown, "key", key)
		case keyEnabled:
			if err := internal.SendToDevice(vkb.fd, internal.EvKey, key, KeyPressed); err != nil {
				vkb.invalidate()
				serr := serror.New(err, linuxinternal.TraitIoctl, map[string]any{"keyboard": vkb.Name, "event": "KeyPressed", "key": key})
				return serr
			}
		}
	}

	if err := internal.SendToDevice(vkb.fd, internal.EvSyn, internal.SynReport, 0); err != nil {
		vkb.invalidate()
		serr := serror.New(err, linuxinternal.TraitIoctl, map[string]any{"event": "SynReport"})
		return serr
	}

	for _, key := range keys {
		if vkb.keys[key] == keyEnabled {
			vkb.keys[key] = keyDown
		}
	}

	return nil
}

func (vkb *VirtualKeyboard) KeysUp(keys ...uint16) error {
	if !vkb.usable {
		return serror.New(internal.ErrDeviceUnusable, internal.TraitDevice, map[string]any{"keyboard": vkb.Name})
	}

	vkb.mu.Lock()
	defer vkb.mu.Unlock()

	for _, key := range keys {
		switch vkb.keys[key] {
		case keyError:
			slog.Warn(WarnKeyError, "key", key)
		case keyEnabled:
			slog.Warn(WarnKeyUp, "key", key)
		case keyDown:
			if err := internal.SendToDevice(vkb.fd, internal.EvKey, key, KeyReleased); err != nil {
				vkb.invalidate()
				serr := serror.New(err, linuxinternal.TraitIoctl, map[string]any{"keyboard": vkb.Name, "event": "KeyPressed", "key": key})
				return serr
			}
		}
	}

	if err := internal.SendToDevice(vkb.fd, internal.EvSyn, internal.SynReport, 0); err != nil {
		vkb.invalidate()
		serr := serror.New(err, linuxinternal.TraitIoctl, map[string]any{"keyboard": vkb.Name, "event": "SynReport"})
		return serr
	}

	for _, key := range keys {
		if vkb.keys[key] == keyDown {
			vkb.keys[key] = keyEnabled
		}
	}

	return nil
}

// utility VirtualKeyboard builder for apps
// ─────────────────────────────────────────────────────────────
//

type virtualKeyboardOpt struct {
	name    string
	bustype uint16
	vendor  uint16
	product uint16
	version uint16

	keysToEnable []int
}

type VirtualKeyboardOption func(*virtualKeyboardOpt)

func WithName(name string) VirtualKeyboardOption {
	return func(vko *virtualKeyboardOpt) {
		vko.name = name
	}
}

func WithBustype(bustype uint16) VirtualKeyboardOption {
	return func(vko *virtualKeyboardOpt) {
		if (bustype != unix.BUS_USB) && (bustype != unix.BUS_VIRTUAL) {
			slog.Warn(internal.WarnInvalidBus, "bustype", bustype)
			bustype = unix.BUS_USB
		}
		vko.bustype = bustype
	}
}

func WithVendor(vendor uint16) VirtualKeyboardOption {
	return func(vko *virtualKeyboardOpt) {
		vko.vendor = vendor
	}
}

func WithProduct(product uint16) VirtualKeyboardOption {
	return func(vko *virtualKeyboardOpt) {
		vko.product = product
	}
}

func WithVersion(version uint16) VirtualKeyboardOption {
	return func(vko *virtualKeyboardOpt) {
		vko.version = version
	}
}

func WithKeys(keys ...int) VirtualKeyboardOption {
	return func(vko *virtualKeyboardOpt) {
		vko.keysToEnable = keys
	}
}

// utility keyboard profiles for VirtualKeyboard
// ─────────────────────────────────────────────────────────────
//

type KeyboardProfile struct {
	internal.Device
	Keys []int
}

func GenericKeyboardProfile() KeyboardProfile {
	return KeyboardProfile{
		Device: internal.Device{
			Bustype: unix.BUS_USB,
			Vendor:  0x1d6b,
			Product: 0x0104,
			Version: 1,
		},
		Keys: slices.Concat(GroupLetters, GroupModifiers, GroupArrows, GroupFunction, GroupNumbers),
	}
}

func MinimalKeyboardProfile() KeyboardProfile {
	return KeyboardProfile{
		Device: internal.Device{
			Bustype: unix.BUS_USB,
			Vendor:  0x1234,
			Product: 0x0001,
			Version: 1,
		},
		Keys: []int{KeyA, KeyZ, KeyEnter, KeySpace},
	}
}

func MediaKeyboardProfile() KeyboardProfile {
	return KeyboardProfile{
		Device: internal.Device{
			Bustype: unix.BUS_USB,
			Vendor:  0x045e,
			Product: 0x07f8,
			Version: 1,
		},
		Keys: GroupMedia,
	}
}

func WithProfile(profile KeyboardProfile) VirtualKeyboardOption {
	return func(vko *virtualKeyboardOpt) {
		vko.name = profile.Name
		vko.vendor = profile.Vendor
		vko.product = profile.Product
		vko.version = profile.Version
		vko.keysToEnable = profile.Keys
	}
}

// ─────────────────────────────────────────────────────────────

func verifyNApplyOpts(opts []VirtualKeyboardOption) *virtualKeyboardOpt {
	vko := &virtualKeyboardOpt{}

	for _, opt := range opts {
		opt(vko)
	}

	if vko.name == "" {
		vko.name = fmt.Sprintf("Virtual-KeyBoard-%s", linuxinternal.ShortID(5))
	}

	if vko.bustype == 0 {
		vko.bustype = unix.BUS_USB
	}

	if vko.vendor == 0 {
		vko.vendor = 1
	}

	if vko.product == 0 {
		vko.product = 1
	}

	if vko.version == 0 {
		vko.version = 1
	}

	if len(vko.keysToEnable) == 0 {
		vko.keysToEnable = GenericKeyboardProfile().Keys
	}

	return vko
}

func NewVirtualKeyboard(opts ...VirtualKeyboardOption) (*VirtualKeyboard, error) {
	vko := verifyNApplyOpts(opts)

	vkb := &VirtualKeyboard{
		Device: internal.Device{
			Name:    vko.name,
			Bustype: vko.bustype,
			Vendor:  vko.vendor,
			Product: vko.product,
			Version: vko.version,
		},

		mu:     sync.Mutex{},
		keys:   [256]keyStatus{},
		errors: map[int]error{},
		usable: true,
	}

	fd, err := unix.Open("/dev/uinput", unix.O_WRONLY|unix.O_NONBLOCK, 0)
	if err != nil {
		serr := serror.New(linuxinternal.ErrOpenFD, linuxinternal.TraitUnix, map[string]any{"device": "keyboard", "unixErr": err})
		return nil, serr
	}
	vkb.fd = fd

	// can send key events
	err = unix.IoctlSetInt(vkb.fd, internal.UISetEvBit, internal.EvKey)
	if err != nil {
		if cerr := unix.Close(fd); cerr != nil {
			serr := serror.New(cerr, linuxinternal.TraitUnix, nil)
			slog.Warn(linuxinternal.WarnFailCloseFD, serror.E(serr))
		}

		serr := serror.New(ErrKeyBitEnableFail, TraitKeyboard, map[string]any{"ioctlErr": err})
		return nil, serr
	}

	// can send sync events
	err = unix.IoctlSetInt(vkb.fd, internal.UISetEvBit, internal.EvSyn)
	if err != nil {
		if cerr := unix.Close(fd); cerr != nil {
			serr := serror.New(cerr, linuxinternal.TraitUnix, nil)
			slog.Warn(linuxinternal.WarnFailCloseFD, serror.E(serr))
		}

		serr := serror.New(ErrSynBitEnableFail, TraitKeyboard, map[string]any{"ioctlErr": err})
		return nil, serr
	}

	// can send keycodes
	for _, keycode := range vko.keysToEnable {
		err = unix.IoctlSetInt(vkb.fd, internal.UISetKeyBit, keycode)
		if err != nil {
			serr := serror.New(err, linuxinternal.TraitIoctl, map[string]any{"key": keycode})
			slog.Warn(WarnKeyEnableFail, serror.E(serr))

			vkb.errors[keycode] = err
			vkb.keys[keycode] = keyError
		} else {
			vkb.keys[keycode] = keyEnabled
		}
	}

	// setup device info
	usetup := internal.UinputSetup{}
	copy(usetup.Name[:], []byte(vkb.Name))
	usetup.ID.Bustype = vkb.Bustype
	usetup.ID.Vendor = vkb.Vendor
	usetup.ID.Product = vkb.Product
	usetup.ID.Version = vkb.Version
	usetup.FFEffectsMax = 0

	_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(vkb.fd), uintptr(internal.UIDevSetup), uintptr(unsafe.Pointer(&usetup)))
	if errno != 0 {
		serr := serror.New(internal.ErrDevSetupFail, linuxinternal.TraitIoctl, map[string]any{"ioctlErr": errno.Error()})
		return nil, serr
	}

	// create device
	err = unix.IoctlSetInt(vkb.fd, internal.UIDevCreate, 0)
	if err != nil {
		vkb.Destroy()

		serr := serror.New(internal.ErrDevCreateFail, linuxinternal.TraitIoctl, map[string]any{"ioctlErr": err})
		return nil, serr
	}

	// wait to register
	time.Sleep(100 * time.Millisecond)

	return vkb, nil
}
