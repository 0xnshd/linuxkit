package keyboard

import "github.com/0xnshd/linuxkit/device/input/internal"

// utility keyboard structs for apps
// ─────────────────────────────────────────────────────────────
//

type Keyboard struct {
	internal.Device

	fd int
}

func (kb *Keyboard) FD() int {
	return kb.fd
}
