package main

import (
	"os"
	"path/filepath"
	"strings"
)

func configureChatGPT(path string) error {
	existing, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	var updated strings.Builder
	for _, line := range strings.SplitAfter(string(existing), "\n") {
		name, _, _ := strings.Cut(strings.TrimSpace(line), " ")
		switch name {
		case "model", "effort", "url":
			// A custom server URL overrides the selected catalog model.
		default:
			updated.WriteString(line)
		}
	}
	if updated.Len() > 0 && !strings.HasSuffix(updated.String(), "\n") {
		updated.WriteByte('\n')
	}
	updated.WriteString("model chatgpt/gpt-6.1-terra\neffort medium\n")

	// Write beside the config so an incomplete write cannot replace it.
	// A temporary file also keeps any existing API keys private.
	f, err := os.CreateTemp(filepath.Dir(path), ".config-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(updated.String())
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
