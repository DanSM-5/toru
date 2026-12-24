package mpv

import (
	"bytes"
	_ "embed"
	"os"
	"path"
)

//go:embed script.lua
var script []byte

func WriteScript() error {
	// Rewrite the script when it changed, e.g. after updating toru
	if current, err := os.ReadFile(getScriptPath()); err == nil && bytes.Equal(current, script) {
		return nil
	}

	return os.WriteFile(getScriptPath(), []byte(script), 0644)
}

func getScriptPath() string {
	return path.Join(os.TempDir(), "toru-mpv-script.lua")
}

func GetScriptPath() string {
	WriteScript()
	return getScriptPath()
}
