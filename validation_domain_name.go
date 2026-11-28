// Copyright 2021-2026 Altessa Solutions Inc. All rights reserved.
// Use of this source code is governed by license that can be found in
// the LICENSE file.

package ozzo_rules

import (
	"strings"

	"github.com/go-ozzo/ozzo-validation/v4"
)

// ErrDomainNameInvalid is the error that returns when a value is not a valid domain name.
var ErrDomainNameInvalid = validation.NewError("validation_domain_name", "must be a valid domain name")

// DomainName creates a validation rule that accepts an empty string or an ASCII
// domain name of at most 253 bytes without a trailing dot. The name must have at
// least two RFC 1123 labels, and the last label cannot be entirely numeric.
// A-labels (xn--) are allowed in any position.
func DomainName() DomainNameRule {
	return DomainNameRule{err: ErrDomainNameInvalid, condition: true}
}

// DomainNameRule is a rule that checks if a value is a valid domain name.
type DomainNameRule struct {
	err       validation.Error
	condition bool
}

// Validate checks if the given value is valid or not.
func (r DomainNameRule) Validate(v any) error {
	if !r.condition {
		return nil
	}

	value, isNil := validation.Indirect(v)
	if isNil {
		return r.err
	}

	s, err := validation.EnsureString(value)
	if err != nil {
		return r.err
	}
	if s == "" {
		return nil
	}

	const (
		maxDomainLength = 253
		maxLabelLength  = 63
	)
	if len(s) > maxDomainLength || !strings.Contains(s, ".") {
		return r.err
	}

	for {
		label, rest, hasDot := strings.Cut(s, ".")
		if len(label) == 0 || len(label) > maxLabelLength || label[0] == '-' || label[len(label)-1] == '-' {
			return r.err
		}

		allDigits := true
		for i := range len(label) {
			c := label[i]
			switch {
			case '0' <= c && c <= '9':
			case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', c == '-':
				allDigits = false
			default:
				return r.err
			}
		}

		if !hasDot {
			if allDigits {
				return r.err
			}
			return nil
		}
		s = rest
	}
}

// When sets the condition that determines if the validation should be performed.
func (r DomainNameRule) When(condition bool) DomainNameRule {
	r.condition = condition
	return r
}

// Error sets the error message for the rule.
func (r DomainNameRule) Error(message string) DomainNameRule {
	r.err = r.err.SetMessage(message)
	return r
}

// ErrorObject sets the error object for the rule.
func (r DomainNameRule) ErrorObject(err validation.Error) DomainNameRule {
	r.err = err
	return r
}
