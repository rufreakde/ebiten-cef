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

package glfw

import "sync/atomic"

// lastScrollPrecise records whether the last scroll event had precise
// (pixel) deltas — a trackpad or a Magic Mouse — rather than the line
// steps of a classic mouse wheel. The scroll callback scales precise
// deltas by 0.1, so an embedder that turns the wheel into pixels needs to
// know which of the two it got.
var lastScrollPrecise atomic.Bool

// LastScrollPrecise reports whether the last scroll event had precise
// deltas.
func LastScrollPrecise() bool {
	return lastScrollPrecise.Load()
}
