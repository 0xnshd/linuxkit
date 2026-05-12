package internal

import (
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

type Device struct {
	Name    string
	Bustype uint16
	Vendor  uint16
	Product uint16
	Version uint16
}

func SendToDevice(fd int, evType, code uint16, value int32) error {
	ev := InputEvent{
		Time:  unix.NsecToTimeval(time.Now().UnixNano()),
		Type:  evType,
		Code:  code,
		Value: value,
	}

	size := int(unsafe.Sizeof(ev))

	_, err := unix.Write(
		fd,
		unsafe.Slice((*byte)(unsafe.Pointer(&ev)), size),
	)

	return err
}
