// Copyright 2021-2026 Altessa Solutions Inc. All rights reserved.
// Use of this source code is governed by license that can be found in
// the LICENSE file.

package ozzo_rules

import (
	"github.com/go-ozzo/ozzo-validation/v4"

	"github.com/altessa-s/ozzo-rules/checkdigit/iso7064"
)

// ErrRsPIBInvalid is the error that returns when a value is not a valid PIB number.
var ErrRsPIBInvalid = validation.NewError("validation_rs_pib_invalid", "invalid PIB number")

// RsPIB is a validation rule that checks if a value is a valid PIB number.
func RsPIB() RsPIBRule {
	return RsPIBRule{condition: true, err: ErrRsPIBInvalid}
}

// RsPIBRule is a rule that checks if a value is a valid PIB number.
// PIB number is a 9-digit number that is used in Serbia to identify legal entities.
type RsPIBRule struct {
	err       validation.Error
	condition bool
}

// Validate checks if the given value is valid or not.
func (r RsPIBRule) Validate(data any) error {
	if !r.condition {
		return nil
	}

	data, isNil := validation.Indirect(data)
	if isNil {
		return r.err
	}

	var ok bool
	switch t := data.(type) {
	case string:
		ok = iso7064.IsValidMod11_10(t)
	case int64:
		ok = iso7064.IsValidMod11_10(t)
	default:
		return r.err
	}

	if !ok {
		return r.err
	}

	return nil
}

// When sets the condition that determines if the validation should be performed.
func (r RsPIBRule) When(condition bool) RsPIBRule {
	r.condition = condition
	return r
}

// Error sets the error message for the rule.
func (r RsPIBRule) Error(message string) RsPIBRule {
	r.err = r.err.SetMessage(message)
	return r
}

// ErrorObject sets the error struct for the rule.
func (r RsPIBRule) ErrorObject(err validation.Error) RsPIBRule {
	r.err = err
	return r
}
