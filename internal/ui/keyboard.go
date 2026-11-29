package ui

import (
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/op"
)

// focusTrap keeps Tab inside what's drawn after it (until the next trap):
// a menu or dialog over everything else. Draw it only while that's open.
//
// Gio has no focus trap in the version this fork builds, so it is a no-op:
// a menu's Tab still walks the widgets behind it. The menus' own keys
// (arrows, Esc, Enter) work as usual.
func focusTrap(gtx C) {}

// focusSoon focuses tag, now or, if it isn't drawn yet, once it is.
func (u *UI) focusSoon(gtx C, tag event.Tag) {
	gtx.Execute(key.FocusCmd{Tag: tag})
	gtx.Execute(op.InvalidateCmd{})
}
