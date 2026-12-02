package main

import (
	"github.com/veandco/go-sdl2/sdl"
)

// Mouse state collected from SDL events. Wheel and click are "edge" values:
// they accumulate between frames and are consumed when Lua reads them.
var mouseState struct {
	wheel   int32
	clicked bool
	rclick  bool
}

// Called from Window.pollEvents.
func mouseOnWheel(dy int32) { mouseState.wheel += dy }

// Accepts any integer-based button type (it differs between go-sdl2 versions).
// SDL numbering: 1 = left, 3 = right.
func mouseOnButton[T ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~int8 | ~int16 | ~int32 | ~int64 | ~int](button T, pressed bool) {
	if !pressed {
		return
	}
	switch int(button) {
	case 1:
		mouseState.clicked = true
	case 3:
		mouseState.rclick = true
	}
}

// Returns mouse position normalized to the game viewport (0..1 on both axes),
// whether it is inside the viewport, and the held button state.
func mouseGet() (nx, ny float32, inside bool, left, right bool) {
	if sys.window == nil {
		return
	}
	mx, my, buttons := sdl.GetMouseState()
	vx, vy, vw, vh := sys.window.GetScaledViewportSize()
	if vw <= 0 || vh <= 0 {
		return
	}
	nx = (float32(mx) - float32(vx)) / float32(vw)
	ny = (float32(my) - float32(vy)) / float32(vh)
	inside = nx >= 0 && nx <= 1 && ny >= 0 && ny <= 1
	b := uint32(buttons)
	left = b&1 != 0
	right = b&4 != 0
	return
}
