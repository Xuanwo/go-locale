//go:build android

package locale

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestDetectViaGetProp(t *testing.T) {
	langs, err := detectViaGetProp()

	t.Logf("langs: %v", langs)
	if err != nil {
		t.Errorf("Expected nil error, got: %v", err)
	}
	if len(langs) == 0 {
		t.Error("Expected non-empty langs, got empty slice")
	}
}

func TestReadAndroidPropertyResult(t *testing.T) {
	shell, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("test relies on shell scripts")
	}
	writeCommand := func(body string) string {
		path := filepath.Join(t.TempDir(), "getprop")
		content := "#!" + shell + "\n" + body + "\n"
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
		return path
	}

	originalPaths := androidGetPropPaths
	t.Cleanup(func() { androidGetPropPaths = originalPaths })

	tests := []struct {
		name    string
		command string
		want    string
		wantOK  bool
	}{
		{"successful empty output", "exit 0", "", true},
		{"failed command with stdout", "printf 'en-US\\n'; exit 1", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			androidGetPropPaths = []string{writeCommand(tt.command)}
			got, ok := readAndroidProperty("persist.sys.locale")
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("readAndroidProperty() = (%q, %v), want (%q, %v)", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
