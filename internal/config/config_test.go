package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name     string
		envVars  map[string]string
		wantID   int
		wantHash string
		wantAddr string
	}{
		{
			name: "all env vars set",
			envVars: map[string]string{
				"TG_APP_ID":   "12345",
				"TG_APP_HASH": "abc123hash",
				"GRPC_ADDR":   "127.0.0.1:9090",
			},
			wantID:   12345,
			wantHash: "abc123hash",
			wantAddr: "127.0.0.1:9090",
		},
		{
			name: "default addr when not set",
			envVars: map[string]string{
				"TG_APP_ID":   "99999",
				"TG_APP_HASH": "hashvalue",
			},
			wantID:   99999,
			wantHash: "hashvalue",
			wantAddr: ":8080",
		},
		{
			name:     "all empty - defaults",
			envVars:  map[string]string{},
			wantID:   0,
			wantHash: "",
			wantAddr: ":8080",
		},
		{
			name: "invalid ID returns 0",
			envVars: map[string]string{
				"TG_APP_ID":   "not-a-number",
				"TG_APP_HASH": "hash",
			},
			wantID:   0,
			wantHash: "hash",
			wantAddr: ":8080",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_ = os.Unsetenv("TG_APP_ID")
			_ = os.Unsetenv("TG_APP_HASH")
			_ = os.Unsetenv("GRPC_ADDR")

			for k, v := range tt.envVars {
				_ = os.Setenv(k, v)
			}

			got := Load()

			if got.ID != tt.wantID {
				t.Errorf("Load() ID = %v, want %v", got.ID, tt.wantID)
			}
			if got.Hash != tt.wantHash {
				t.Errorf("Load() Hash = %v, want %v", got.Hash, tt.wantHash)
			}
			if got.Addr != tt.wantAddr {
				t.Errorf("Load() Addr = %v, want %v", got.Addr, tt.wantAddr)
			}
		})
	}
}
