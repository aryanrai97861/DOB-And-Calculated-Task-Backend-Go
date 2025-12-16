package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCalculateAge(t *testing.T) {
	// Fixed "Now" for deterministic testing would require refactoring CalculateAge to accept current time or using a library.
	// For simple testing, we'll construct dates relative to Now.
	
	now := time.Now()
	
	tests := []struct {
		name string
		dob  time.Time
		want int
	}{
		{
			name: "Born today 20 years ago",
			dob:  now.AddDate(-20, 0, 0),
			want: 20,
		},
		{
			name: "Born yesterday 20 years ago (Age 20)",
			dob:  now.AddDate(-20, 0, -1),
			want: 20,
		},
		{
			name: "Born tomorrow 20 years ago (Age 19)",
			dob:  now.AddDate(-20, 0, 1),
			want: 19,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateAge(tt.dob)
			assert.Equal(t, tt.want, got)
		})
	}
}
