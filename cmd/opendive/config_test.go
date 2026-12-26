package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigureChatGPT(t *testing.T) {
	const settings = "model chatgpt/gpt-6.1-terra\neffort medium\n"
	tests := []struct {
		name     string
		existing string
		want     string
	}{
		{name: "new config", want: settings},
		{
			name:     "switch from a custom server",
			existing: "# model selection\nmodel old\n  model newer\nurl http://localhost:11434/v1\neffort high\nwidth 640\nkey example",
			want:     "# model selection\nwidth 640\nkey example\n" + settings,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config")
			if tt.existing != "" {
				if err := os.WriteFile(path, []byte(tt.existing), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			for range 2 { // Repeated login must not duplicate settings.
				if err := configureChatGPT(path); err != nil {
					t.Fatal(err)
				}
				got, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != tt.want {
					t.Fatalf("config = %q, want %q", got, tt.want)
				}
			}
		})
	}
}
