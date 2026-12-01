// Copyright 2026 The Ebitengine Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build !android && !ios && !js && !nintendosdk && !playstation5

package ebiten

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2/internal/ui"
)

// CursorImage is a mouse cursor made from an image. The system draws and
// moves it, so it never runs behind the mouse, whatever the game's frame
// rate is.
//
// This is a patch of rufreakde/ebiten-cef: upstream has cursor shapes only
// (hajimehoshi/ebiten#2477). It makes the cursor code of the GLFW port
// reachable and adds nothing else.
type CursorImage struct {
	impl *ui.CursorImage
}

// NewCursorImage makes a cursor from img. hotX and hotY are the hot spot, the
// pixel of the image that points, counted from the image's top-left corner.
//
// pixelsPerPoint is how many pixels of img make one point of the screen: the
// device scale factor of the monitor the image was made for (1 for an image
// of plain pixels). macOS shows a cursor at its size in points, so an image
// made at the scale of a Retina screen stays sharp; the other systems show
// the image's pixels as they are.
//
// NewCursorImage must be called while the game runs, and returns an error
// when the system refuses the image or has no cursor (the Linux framebuffer).
// The image is copied: a later change of img does not change the cursor.
//
// NewCursorImage is concurrent-safe.
func NewCursorImage(img image.Image, hotX, hotY int, pixelsPerPoint float64) (*CursorImage, error) {
	impl, err := ui.Get().NewCursorImage(img, hotX, hotY, pixelsPerPoint)
	if err != nil {
		return nil, err
	}
	return &CursorImage{impl: impl}, nil
}

// SetCursorImage shows c as the cursor of the window, in place of the cursor
// shape, while the cursor mode is visible. nil shows the cursor shape again
// (SetCursorShape).
//
// Showing another image is cheap: a game can animate its cursor by making its
// frames once and calling SetCursorImage with each of them in turn.
//
// SetCursorImage is concurrent-safe.
func SetCursorImage(c *CursorImage) {
	if c == nil {
		ui.Get().SetCursorImage(nil)
		return
	}
	ui.Get().SetCursorImage(c.impl)
}

// Dispose frees the cursor. When it is the cursor shown, the cursor shape
// shows again. A disposed CursorImage must not be used again.
//
// Dispose is concurrent-safe.
func (c *CursorImage) Dispose() {
	if c == nil || c.impl == nil {
		return
	}
	ui.Get().DisposeCursorImage(c.impl)
	c.impl = nil
}
