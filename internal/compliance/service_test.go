package compliance

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestResolveConsentLookup(t *testing.T) {
	databaseErr := errors.New("database unavailable")
	tests := []struct {
		name        string
		granted     bool
		err         error
		wantGranted bool
		wantErr     error
	}{
		{name: "active grant", granted: true, wantGranted: true},
		{name: "active denial", granted: false},
		{name: "missing record denies consent", err: pgx.ErrNoRows},
		{name: "database error remains visible", err: databaseErr, wantErr: databaseErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			granted, err := resolveConsentLookup(tt.granted, tt.err)
			if granted != tt.wantGranted {
				t.Fatalf("resolveConsentLookup() granted = %t, want %t", granted, tt.wantGranted)
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("resolveConsentLookup() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
