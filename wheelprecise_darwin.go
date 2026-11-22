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

//go:build !ios

package ebiten

import "github.com/hajimehoshi/ebiten/v2/internal/glfw"

// IsWheelPrecise reports whether the last wheel input had precise deltas
// (a trackpad or a Magic Mouse on macOS). Wheel reports such deltas
// scaled by 0.1, so one unit is about 10 pixels, while one unit of a
// classic mouse wheel is one line. False on every other platform, whose
// Wheel values are always line steps.
//
// rufreakde/ebiten-cef only: an embedder that forwards the wheel to a
// browser in pixels needs the difference.
func IsWheelPrecise() bool {
	return glfw.LastScrollPrecise()
}
