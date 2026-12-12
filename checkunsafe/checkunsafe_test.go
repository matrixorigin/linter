// Copyright 2026 Matrix Origin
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

package checkunsafe

import "testing"

func TestMessageUsesSourceProvenance(t *testing.T) {
	for _, tt := range []struct {
		name, pkg, file string
		cgo, allowed    bool
	}{
		{"historic cgo", "github.com/matrixorigin/matrixone/pkg/common/docfilter", "cbitmap.go", true, true},
		{"ordinary cooked-looking file", "github.com/matrixorigin/matrixone/pkg/common/docfilter", "cbitmap.cgo1.go", false, false},
		{"linux cgo source", "github.com/matrixorigin/matrixone/pkg/common/malloc", "c_allocator_linux.go", true, true},
		{"ordinary approved source", "github.com/matrixorigin/matrixone/pkg/common/docfilter", "filter.go", false, true},
		{"compression overlap helper", "github.com/matrixorigin/matrixone/pkg/objectio", "compression_overlap.go", false, true},
		{"object writer remains forbidden", "github.com/matrixorigin/matrixone/pkg/objectio", "writer.go", false, false},
		{"ARM64 narrow SIMD view", "github.com/matrixorigin/matrixone/pkg/vectorindex/metric", "distance_func_narrow_arm64.go", false, true},
		{"AMD64 bf16 SIMD view", "github.com/matrixorigin/matrixone/pkg/vectorindex/metric", "distance_func_narrow_amd64.go", false, true},
		{"AMD64 f16 SIMD view", "github.com/matrixorigin/matrixone/pkg/vectorindex/metric", "distance_func_narrow_f16_amd64.go", false, true},
		{"scalar metric remains forbidden", "github.com/matrixorigin/matrixone/pkg/vectorindex/metric", "distance_func_narrow.go", false, false},
		{"XCall SDK bridge", "github.com/matrixorigin/matrixone/pkg/common/xcall", "xcall.go", false, true},
		{"XCall bridge tests remain forbidden", "github.com/matrixorigin/matrixone/pkg/common/xcall", "xcall_test.go", false, false},
		{"usearch search through the XCall SDK", "github.com/matrixorigin/matrixone/pkg/vectorindex/usearchex", "search.go", false, true},
		{"usearch search as historic cgo", "github.com/matrixorigin/matrixone/pkg/vectorindex/usearchex", "search.go", true, true},
		{"XCall usearch bridge tests remain forbidden", "github.com/matrixorigin/matrixone/pkg/common/xcall", "usearch_test.go", false, false},
		{"XCall builtin remains forbidden", "github.com/matrixorigin/matrixone/pkg/sql/plan/function", "cxcall.go", false, false},
		{"unrelated cgo source", "github.com/matrixorigin/matrixone/pkg/common/docfilter", "other.go", true, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := Message(tt.pkg, tt.file, tt.cgo); (got == "") != tt.allowed {
				t.Fatalf("message %q; allowed=%v", got, tt.allowed)
			}
		})
	}
}
