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
	return []string{resolveAndroidLocale(readAndroidProperty)}, nil
}

func readAndroidProperty(key string) string {
	for _, path := range androidGetPropPaths {
		cmd := exec.Command(path, key)
		var out bytes.Buffer
		cmd.Stdout = &out
		err := cmd.Run()
		if err != nil {
			continue
		}
		content := strings.TrimSpace(out.String())
		if content == "" {
			continue
		}
		return content
	}
	return ""
}
