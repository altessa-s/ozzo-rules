// Copyright 2021-2026 Altessa Solutions Inc. All rights reserved.
// Use of this source code is governed by license that can be found in
// the LICENSE file.

package iso7064_test

import (
	"testing"

	"github.com/altessa-s/ozzo-rules/checkdigit/iso7064"
)

func TestMod11_10_Examples(t *testing.T) {
	ok, err := iso7064.Mod11_10("123456788")
	if err != nil || !ok {
		t.Fatalf("Mod11_10(%q) = %v, %v; want true, nil", "123456788", ok, err)
	}
	if !iso7064.IsValidMod11_10("123456788") {
		t.Fatalf("IsValidMod11_10(%q) = false; want true", "123456788")
	}
	if !iso7064.IsValidMod11_10(int64(123456788)) {
		t.Fatalf("IsValidMod11_10(%d) = false; want true", 123456788)
	}
}

func TestMod11_10_InvalidInput(t *testing.T) {
	cases := []struct {
		name string
		in   string
	}{
		{name: "empty", in: ""},
		{name: "short", in: "123"},
		{name: "long", in: "1234567890"},
		{name: "non_digit", in: "12345678x"},
		{name: "sign", in: "+12345678"},
		{name: "unicode_digits", in: "１２３４５６７８９"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ok, err := iso7064.Mod11_10(tc.in)
			if err == nil || ok {
				t.Fatalf("Mod11_10(%q) = %v, %v; want false and an error", tc.in, ok, err)
			}
		})
	}
}

func TestMod11_10_Int64_NegativeIsInvalid(t *testing.T) {
	ok, err := iso7064.Mod11_10(int64(-1))
	if err == nil || ok {
		t.Fatalf("Mod11_10(-1) = %v, %v; want false and an error", ok, err)
	}
}

func TestMod11_10_StringLeadingZeros_Accepted(t *testing.T) {
	// Leading zeros cannot be represented via int64; the string form must be
	// evaluated rather than rejected.
	if _, err := iso7064.Mod11_10("012345678"); err != nil {
		t.Fatalf("Mod11_10(%q) error = %v; want nil", "012345678", err)
	}
}

func TestMod11_10_GeneratedCheckDigits_AreValid(t *testing.T) {
	// For any 8 digits there is exactly one check digit d in [0..9] with
	// (product + d) % 10 == 1.
	for _, data8 := range []string{"00000000", "11111111", "12345678", "87654321", "99999999"} {
		product, sum := int64(10), int64(0)
		for i := range 8 {
			n := int64(data8[i] - '0')
			if sum = (n + product) % 10; sum == 0 {
				sum = 10
			}
			product = (2 * sum) % 11
		}
		full := data8 + string(byte('0'+(1-(product%10)+10)%10))

		for d := byte('0'); d <= '9'; d++ {
			candidate := data8 + string(d)
			want := candidate == full
			if got := iso7064.IsValidMod11_10(candidate); got != want {
				t.Fatalf("IsValidMod11_10(%q) = %v; want %v", candidate, got, want)
			}
		}
	}
}
