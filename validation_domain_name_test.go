// Copyright 2021-2026 Altessa Solutions Inc. All rights reserved.
// Use of this source code is governed by license that can be found in
// the LICENSE file.

package ozzo_rules

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/go-ozzo/ozzo-validation/v4"
)

func TestDomainNameRule(t *testing.T) {
	type namedString string
	valid := "example.com"
	invalid := "localhost"
	label63 := strings.Repeat("a", 63)
	prefix := strings.Repeat(label63+".", 3)
	tests := []struct {
		name    string
		value   any
		wantErr bool
	}{
		{"empty", "", false},
		{"two one-byte labels", "a.b", false},
		{"mixed case and internal hyphen", "3-Mail.Example.COM", false},
		{"numeric first label", "123.com", false},
		{"mixed final label", "example.123a", false},
		{"hyphen in final label", "example.1-2", false},
		{"IDN final label", "example.xn--p1ai", false},
		{"IDN labels", "xn--80a1acny.xn--p1ai", false},
		{"63-byte label", label63 + ".com", false},
		{"64-byte label", label63 + "a.com", true},
		{"64-byte final label", "a." + label63 + "a", true},
		{"253-byte domain", prefix + strings.Repeat("b", 61), false},
		{"254-byte domain", prefix + strings.Repeat("b", 62), true},
		{"single label", invalid, true},
		{"numeric final label", "a.123", true},
		{"IPv4 address", "1.2.3.4", true},
		{"leading hyphen", "-a.com", true},
		{"trailing hyphen", "a-.com", true},
		{"final label ending in hyphen", "a.com-", true},
		{"leading dot", ".example.com", true},
		{"trailing dot", "example.com.", true},
		{"empty interior label", "a..com", true},
		{"Unicode labels", "почта.рф", true},
		{"Unicode Kelvin sign", "K.com", true},
		{"Unicode full stop", "example。com", true},
		{"invalid byte", "\xff.com", true},
		{"underscore", "a_b.com", true},
		{"space", "example.com ", true},
		{"email address", "user@example.com", true},
		{"valid pointer", &valid, false},
		{"invalid pointer", &invalid, true},
		{"nil pointer", (*string)(nil), true},
		{"nil", nil, true},
		{"named string", namedString(valid), false},
		{"byte slice", []byte(valid), false},
		{"driver valuer", sql.NullString{String: valid, Valid: true}, false},
		{"integer", 123, true},
		{"non-string Stringer", domainNameStringer{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := DomainName().Validate(tt.value)
			if !tt.wantErr {
				if err != nil {
					t.Errorf("expected no error but got: %v", err)
				}
				return
			}

			if got, ok := err.(validation.Error); !ok || got.Code() != "validation_domain_name" ||
				got.Error() != ErrDomainNameInvalid.Error() {
				t.Errorf("expected validation_domain_name (%s), got: %v", ErrDomainNameInvalid, err)
			}
		})
	}
}

func TestDomainNameRule_When(t *testing.T) {
	if err := DomainName().When(false).Validate("localhost"); err != nil {
		t.Errorf("expected no error when condition is false, got: %v", err)
	}
	if err := DomainName().When(true).Validate("localhost"); err == nil {
		t.Error("expected error when condition is true and domain name is invalid")
	}
}

func TestDomainNameRule_Error(t *testing.T) {
	const customMsg = "custom domain name message"
	err := DomainName().Error(customMsg).Validate("localhost")
	if got, ok := err.(validation.Error); !ok || got.Code() != ErrDomainNameInvalid.Code() || got.Error() != customMsg {
		t.Errorf("expected %s with message %q, got: %v", ErrDomainNameInvalid.Code(), customMsg, err)
	}
}

func TestDomainNameRule_ErrorObject(t *testing.T) {
	customErr := validation.NewError("custom_code", "custom message")
	err := DomainName().ErrorObject(customErr).Validate("localhost")
	if got, ok := err.(validation.Error); !ok || got.Code() != customErr.Code() || got.Error() != customErr.Error() {
		t.Errorf("expected custom error %s (%s), got: %v", customErr.Code(), customErr, err)
	}
}

type domainNameStringer struct{}

func (domainNameStringer) String() string { return "example.com" }
