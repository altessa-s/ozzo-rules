// Copyright 2021-2026 Altessa Solutions Inc. All rights reserved.
// Use of this source code is governed by license that can be found in
// the LICENSE file.

package ozzo_rules

import (
	"github.com/go-ozzo/ozzo-validation/v4"
)

// ErrTimeOfDayInvalid is the error that returns when a value is not a valid time of day.
var ErrTimeOfDayInvalid = validation.NewError("validation_time_of_day", "must be a valid time of day in HH:MM format")

// TimeOfDay creates a validation rule that accepts an empty string or a
// 24-hour time in HH:MM format with leading zeros.
func TimeOfDay() TimeOfDayRule {
	return TimeOfDayRule{err: ErrTimeOfDayInvalid, condition: true}
}

// TimeOfDayRule is a rule that checks if a value is a valid time of day.
type TimeOfDayRule struct {
	err       validation.Error
	condition bool
}

// Validate checks if the given value is valid or not.
func (r TimeOfDayRule) Validate(v any) error {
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

	if len(s) != len("HH:MM") || s[2] != ':' ||
		s[0] < '0' || s[0] > '2' || s[1] < '0' || s[1] > '9' || (s[0] == '2' && s[1] > '3') ||
		s[3] < '0' || s[3] > '5' || s[4] < '0' || s[4] > '9' {
		return r.err
	}

	return nil
}

// When sets the condition that determines if the validation should be performed.
func (r TimeOfDayRule) When(condition bool) TimeOfDayRule {
	r.condition = condition
	return r
}

// Error sets the error message for the rule.
func (r TimeOfDayRule) Error(message string) TimeOfDayRule {
	r.err = r.err.SetMessage(message)
	return r
}

// ErrorObject sets the error object for the rule.
func (r TimeOfDayRule) ErrorObject(err validation.Error) TimeOfDayRule {
	r.err = err
	return r
}
