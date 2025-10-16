package eqdb

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestPasswordHashing(t *testing.T) {
	tests := []struct {
		name         string
		username     string
		password     string
		expectedHash string
		useLegacy    bool
	}{
		// Basic password tests
		{
			name:         "simple password",
			username:     "testuser1",
			password:     "blahblahblah",
			expectedHash: "25f683212e147aad3a11a8dd89b8de988be57349",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test verification
			verifyResult := HashPassword(tt.password)
			if diff := cmp.Diff(tt.expectedHash, verifyResult); diff != "" {
				t.Errorf("Verification failed: %s", diff)
			}
		})
	}
}
