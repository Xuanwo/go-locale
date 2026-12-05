package locale

import (
	"errors"
	"reflect"
	"testing"
)

var allAndroidLocalePropertyKeys = []string{
	"persist.sys.locale",
	"persist.sys.language",
	"persist.sys.country",
	"persist.sys.localevar",
	"ro.product.locale",
	"ro.product.locale.language",
	"ro.product.locale.region",
}

func TestResolveAndroidLocale(t *testing.T) {
	tests := []struct {
		name       string
		properties map[string]string
		failed     []string
		want       string
		wantOK     bool
	}{
		{
			name: "persist sys locale takes precedence",
			properties: map[string]string{
				"persist.sys.locale":         "zh-Hans-CN",
				"persist.sys.language":       "pt",
				"persist.sys.country":        "BR",
				"persist.sys.localevar":      "valencia",
				"ro.product.locale":          "en-US",
				"ro.product.locale.language": "fr",
				"ro.product.locale.region":   "FR",
			},
			want:   "zh-Hans-CN",
			wantOK: true,
		},
		{
			name: "legacy user locale takes precedence over product locale",
			properties: map[string]string{
				"persist.sys.language": "pt",
				"persist.sys.country":  "BR",
				"ro.product.locale":    "en-US",
			},
			want:   "pt-BR",
			wantOK: true,
		},
		{
			name: "legacy user locale includes variant",
			properties: map[string]string{
				"persist.sys.language":  "ca",
				"persist.sys.country":   "ES",
				"persist.sys.localevar": "valencia",
				"ro.product.locale":     "en-US",
			},
			want:   "ca-ES-valencia",
			wantOK: true,
		},
		{
			name: "legacy user locale without country",
			properties: map[string]string{
				"persist.sys.language":  "sl",
				"persist.sys.localevar": "rozaj",
				"ro.product.locale":     "en-US",
			},
			want:   "sl-rozaj",
			wantOK: true,
		},
		{
			name: "product locale takes precedence over product locale components",
			properties: map[string]string{
				"ro.product.locale":          "en-GB",
				"ro.product.locale.language": "fr",
				"ro.product.locale.region":   "FR",
			},
			want:   "en-GB",
			wantOK: true,
		},
		{
			name: "product locale components",
			properties: map[string]string{
				"ro.product.locale.language": "fr",
				"ro.product.locale.region":   "CA",
			},
			want:   "fr-CA",
			wantOK: true,
		},
		{
			name:       "product locale defaults after successful empty reads",
			properties: map[string]string{},
			want:       "en-US",
			wantOK:     true,
		},
		{
			name: "partial product locale components use per-component defaults",
			properties: map[string]string{
				"ro.product.locale.language": "fr",
			},
			want:   "fr-US",
			wantOK: true,
		},
		{
			name:       "all property probes fail",
			properties: map[string]string{},
			failed:     allAndroidLocalePropertyKeys,
			want:       "en-US",
			wantOK:     false,
		},
		{
			name:       "successful empty property before later failures",
			properties: map[string]string{},
			failed: []string{
				"persist.sys.language",
				"ro.product.locale",
				"ro.product.locale.language",
				"ro.product.locale.region",
			},
			want:   "en-US",
			wantOK: true,
		},
		{
			name: "product language after failed probes",
			properties: map[string]string{
				"ro.product.locale.language": "fr",
			},
			failed: []string{
				"persist.sys.locale",
				"persist.sys.language",
				"ro.product.locale",
				"ro.product.locale.region",
			},
			want:   "fr-US",
			wantOK: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			failed := make(map[string]bool, len(tt.failed))
			for _, key := range tt.failed {
				failed[key] = true
			}
			getProperty := func(key string) (string, bool) {
				if failed[key] {
					return "", false
				}
				return tt.properties[key], true
			}
			got, gotOK := resolveAndroidLocale(getProperty)
			if got != tt.want || gotOK != tt.wantOK {
				t.Errorf("resolveAndroidLocale() = (%q, %v), want (%q, %v)", got, gotOK, tt.want, tt.wantOK)
			}
		})
	}
}

func TestDetectViaAndroidProperties(t *testing.T) {
	tests := []struct {
		name        string
		getProperty func(string) (string, bool)
		want        []string
		wantErr     error
	}{
		{
			name: "all property probes fail",
			getProperty: func(string) (string, bool) {
				return "", false
			},
			wantErr: ErrNotDetected,
		},
		{
			name: "successful empty probes use product defaults",
			getProperty: func(string) (string, bool) {
				return "", true
			},
			want: []string{"en-US"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := detectViaAndroidProperties(tt.getProperty)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("detectViaAndroidProperties() error = %v, want %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("detectViaAndroidProperties() = %v, want %v", got, tt.want)
			}
		})
	}
}
