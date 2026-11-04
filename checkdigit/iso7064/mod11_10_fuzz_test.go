// Copyright 2021-2026 Altessa Solutions Inc. All rights reserved.
// Use of this source code is governed by license that can be found in
// the LICENSE file.

package iso7064_test

import (
	"testing"

	"github.com/altessa-s/ozzo-rules/checkdigit/iso7064"
)

// FuzzMod11_10_String checks that Mod11_10 never panics, that IsValidMod11_10
// agrees with it, and that an error never comes with a valid result.
func FuzzMod11_10_String(f *testing.F) {
	for _, s := range []string{"123456788", "000000001", "invalid", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, in string) {
		ok, err := iso7064.Mod11_10(in)
		if err != nil && ok {
			t.Fatalf("Mod11_10(%q) = true with error %v", in, err)
		}
		if got := iso7064.IsValidMod11_10(in); got != ok {
			t.Fatalf("IsValidMod11_10(%q) = %v; Mod11_10 = %v", in, got, ok)
		}
	})
}
