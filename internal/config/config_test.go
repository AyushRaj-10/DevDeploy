package config

import (
	"strings"
	"testing"
)

func TestNormalizeDatabaseURL(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantQuery string
		wantErr   bool
	}{
		{
			name:    "empty",
			input:   "   ",
			wantErr: true,
		},
		{
			name:    "invalid scheme",
			input:   "mysql://user:pass@localhost:3306/db",
			wantErr: true,
		},
		{
			name:      "adds sslmode require when missing",
			input:     "postgresql://user:secret@ep-demo.neon.tech/devdeploy",
			wantQuery: "sslmode=require",
			wantErr:   false,
		},
		{
			name:      "enforces sslmode require when disable",
			input:     "postgres://user:secret@ep-demo.neon.tech/devdeploy?sslmode=disable",
			wantQuery: "sslmode=require",
			wantErr:   false,
		},
		{
			name:      "preserves existing sslmode require",
			input:     "postgresql://user:secret@ep-demo.neon.tech/devdeploy?sslmode=require",
			wantQuery: "sslmode=require",
			wantErr:   false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeDatabaseURL(tc.input)
			if (err != nil) != tc.wantErr {
				t.Fatalf("normalizeDatabaseURL() error = %v, wantErr %v", err, tc.wantErr)
			}
			if !tc.wantErr && !strings.Contains(got, tc.wantQuery) {
				t.Fatalf("expected %q to contain %q", got, tc.wantQuery)
			}
		})
	}
}
