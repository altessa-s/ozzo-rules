// Copyright 2021-2026 Altessa Solutions Inc. All rights reserved.
// Use of this source code is governed by license that can be found in
// the LICENSE file.

package ozzo_rules

import (
	"database/sql"
	"testing"

	"github.com/go-ozzo/ozzo-validation/v4"
)

func TestTimeOfDayRule(t *testing.T) {
	type namedString string
	valid := "07:30"
	invalid := "24:00"
	tests := []struct {
		name    string
		value   any
		wantErr bool
	}{
		{"midnight", "00:00", false},
		{"last minute", "23:59", false},
		{"leading zero", valid, false},
		{"empty", "", false},
		{"hour out of range", invalid, true},
		{"single digit hour", "7:30", true},
		{"single digit minute", "07:3", true},
		{"seconds", "07:30:00", true},
		{"wrong separator", "07h30", true},
		{"minute out of range", "07:60", true},
		{"leading space", " 07:30", true},
		{"trailing space", "07:30 ", true},
		{"full-width digits", "０７:３０", true},
		{"non-digit hour", "0a:30", true},
		{"non-digit minute", "07:3a", true},
		{"valid pointer", &valid, false},
		{"invalid pointer", &invalid, true},
		{"nil pointer", (*string)(nil), true},
		{"nil", nil, true},
		{"named string", namedString(valid), false},
		{"byte slice", []byte(valid), false},
		{"driver valuer", sql.NullString{String: valid, Valid: true}, false},
		{"integer", 730, true},
		{"non-string Stringer", timeOfDayStringer{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := TimeOfDay().Validate(tt.value)
			if !tt.wantErr {
				if err != nil {
					t.Errorf("expected no error but got: %v", err)
				}
				return
			}

			if got, ok := err.(validation.Error); !ok || got.Code() != "validation_time_of_day" ||
				got.Error() != ErrTimeOfDayInvalid.Error() {
				t.Errorf("expected validation_time_of_day (%s), got: %v", ErrTimeOfDayInvalid, err)
			}
		})
	}
}

func TestTimeOfDayRule_When(t *testing.T) {
	if err := TimeOfDay().When(false).Validate("24:00"); err != nil {
		t.Errorf("expected no error when condition is false, got: %v", err)
	}
	if err := TimeOfDay().When(true).Validate("24:00"); err == nil {
		t.Error("expected error when condition is true and time of day is invalid")
	}
}

func TestTimeOfDayRule_Error(t *testing.T) {
	const customMsg = "custom time of day message"
	err := TimeOfDay().Error(customMsg).Validate("24:00")
	if err == nil || err.Error() != customMsg {
		t.Errorf("expected error message %q, got: %v", customMsg, err)
	}
}

func TestTimeOfDayRule_ErrorObject(t *testing.T) {
	customErr := validation.NewError("custom_code", "custom message")
	err := TimeOfDay().ErrorObject(customErr).Validate("24:00")
	if got, ok := err.(validation.Error); !ok || got.Code() != customErr.Code() || got.Error() != customErr.Error() {
		t.Errorf("expected custom error %s (%s), got: %v", customErr.Code(), customErr, err)
	}
}

func BenchmarkTimeOfDayValidation(b *testing.B) {
	values := []string{"00:00", "07:30", "23:59", "24:00", "07:60", ""}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, value := range values {
			_ = TimeOfDay().Validate(value)
		}
	}
}

type timeOfDayStringer struct{}

func (timeOfDayStringer) String() string { return "07:30" }
