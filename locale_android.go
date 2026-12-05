//go:build android

package locale

import (
	"bytes"
	"os/exec"
	"strings"
)

var detectors = []detector{
	detectViaEnvLanguage,
	detectViaEnvLc,
	detectViaGetProp,
}

var androidGetPropPaths = []string{
	"/system/bin/getprop",
	"getprop",
}

func detectViaGetProp() ([]string, error) {
	return detectViaAndroidProperties(readAndroidProperty)
}

func readAndroidProperty(key string) (string, bool) {
	readSucceeded := false
	for _, path := range androidGetPropPaths {
		cmd := exec.Command(path, key)
		var out bytes.Buffer
		cmd.Stdout = &out
		err := cmd.Run()
		if err != nil {
			continue
		}
		readSucceeded = true
		content := strings.TrimSpace(out.String())
		if content == "" {
			continue
		}
		return content, true
	}
	return "", readSucceeded
}
