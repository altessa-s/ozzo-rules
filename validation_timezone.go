// Copyright 2021-2026 Altessa Solutions Inc. All rights reserved.
// Use of this source code is governed by license that can be found in
// the LICENSE file.

package ozzo_rules

import (
	"time"

	"github.com/go-ozzo/ozzo-validation/v4"
)

// ErrTimezoneInvalid is the error that returns when a value is not a valid timezone.
var ErrTimezoneInvalid = validation.NewError("validation_timezone", "must be valid timezone")

// TimezoneOrNil creates a validation rule that allows nil values.
func TimezoneOrNil() TimezoneRule {
	return TimezoneRule{err: ErrTimezoneInvalid, condition: true, allowNil: true}
}

// Timezone creates a validation rule that accepts non-empty names supported by
// time.LoadLocation and common timezone abbreviations.
func Timezone() TimezoneRule {
	return TimezoneRule{err: ErrTimezoneInvalid, condition: true}
}

// TimezoneStrict creates a validation rule that accepts names supported by
// time.LoadLocation, excluding the empty string and Local. Abbreviations are
// accepted only when the zone database loads them as zones. The result
// depends on the zone data available to the process, and names are not
// case-normalized: case-insensitive file systems may accept other spellings,
// so store the canonical name returned by (*time.Location).String.
func TimezoneStrict() TimezoneRule {
	return TimezoneRule{err: ErrTimezoneInvalid, condition: true, strict: true}
}

// TimezoneRule is a rule that checks if a value is a valid timezone.
type TimezoneRule struct {
	err       validation.Error
	condition bool
	allowNil  bool
	strict    bool
}

// Validate checks if the given value is valid or not.
func (r TimezoneRule) Validate(v any) error {
	if !r.condition {
		return nil
	}

	value, isNil := validation.Indirect(v)
	if isNil {
		if r.allowNil {
			return nil
		}
		return r.err
	}

	tzone, err := validation.EnsureString(value)
	if err != nil {
		return r.err
	}

	if tzone == "" || (r.strict && tzone == "Local") {
		return r.err
	}

	_, err = time.LoadLocation(tzone)
	if err != nil {
		if !r.strict && isKnownTimezoneAbbreviation(tzone) {
			return nil
		}
		return r.err
	}

	return nil
}

// When sets the condition that determines if the validation should be performed.
func (r TimezoneRule) When(condition bool) TimezoneRule {
	r.condition = condition
	return r
}

// Error sets the error message for the rule.
func (r TimezoneRule) Error(message string) TimezoneRule {
	r.err = r.err.SetMessage(message)
	return r
}

// ErrorObject sets the error object for the rule.
func (r TimezoneRule) ErrorObject(err validation.Error) TimezoneRule {
	r.err = err
	return r
}

// isKnownTimezoneAbbreviation checks if the given string is a known timezone abbreviation.
func isKnownTimezoneAbbreviation(tz string) bool {
	return knownTimezoneAbbreviations[tz]
}

// knownTimezoneAbbreviations lists common abbreviations that the non-strict
// rules accept even when time.LoadLocation does not recognize them.
var knownTimezoneAbbreviations = map[string]bool{
	"PST": true, // Pacific Standard Time
	"CST": true, // Central Standard Time
	// "EST" is handled by time.LoadLocation, so not included here
	"MST":  true, // Mountain Standard Time
	"PDT":  true, // Pacific Daylight Time
	"CDT":  true, // Central Daylight Time
	"EDT":  true, // Eastern Daylight Time
	"MDT":  true, // Mountain Daylight Time
	"GMT":  true, // Greenwich Mean Time
	"BST":  true, // British Summer Time
	"IST":  true, // Indian Standard Time
	"JST":  true, // Japan Standard Time
	"KST":  true, // Korea Standard Time
	"AEST": true, // Australian Eastern Standard Time
	"AEDT": true, // Australian Eastern Daylight Time
	"AWST": true, // Australian Western Standard Time
	"ACST": true, // Australian Central Standard Time
	"ACDT": true, // Australian Central Daylight Time
	"NZST": true, // New Zealand Standard Time
	"NZDT": true, // New Zealand Daylight Time
}
