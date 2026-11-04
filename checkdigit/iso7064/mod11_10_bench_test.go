// Copyright 2021-2026 Altessa Solutions Inc. All rights reserved.
// Use of this source code is governed by license that can be found in
// the LICENSE file.

package iso7064_test

import (
	"testing"

	"github.com/altessa-s/ozzo-rules/checkdigit/iso7064"
)

func BenchmarkMod11_10_String(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = iso7064.Mod11_10("123456788")
	}
}

func BenchmarkMod11_10_Int64(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = iso7064.Mod11_10(int64(123456788))
	}
}
