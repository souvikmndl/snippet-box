package models

import (
	"testing"

	"github.com/souviks72/snippetbox/internal/assert"
)

func TestUserModelExists(t *testing.T) {
	// Skip the test if the "-short" flag is privided when running the test
	if testing.Short() {
		t.Skip("Models: skipping integration test")
	}
	tests := []struct {
		name   string
		userID int
		want   bool
	}{
		{
			name:   "Valid ID",
			userID: 1,
			want:   true,
		}, {
			name:   "Zero ID",
			userID: 0,
			want:   false,
		}, {
			name:   "Non-existent ID",
			userID: 2,
			want:   false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := newTestDB(t)

			// user model with test db
			m := UserModel{db}

			exists, err := m.Exists(tc.userID)
			assert.Equal(t, exists, tc.want)
			assert.NilError(t, err)
		})
	}
}
