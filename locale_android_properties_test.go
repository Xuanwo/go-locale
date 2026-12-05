package locale

import "testing"

func TestResolveAndroidLocale(t *testing.T) {
	tests := []struct {
		name       string
		properties map[string]string
		want       string
	}{
		{
			name: "persist sys locale takes precedence",
			properties: map[string]string{
				"persist.sys.locale":         "zh-Hans-CN",
				"persist.sys.language":       "pt",
				"persist.sys.country":        "BR",
				"persist.sys.localevar":      "POSIX",
				"ro.product.locale":          "en-US",
				"ro.product.locale.language": "fr",
				"ro.product.locale.region":   "FR",
			},
			want: "zh-Hans-CN",
		},
		{
			name: "legacy user locale takes precedence over product locale",
			properties: map[string]string{
				"persist.sys.language": "pt",
				"persist.sys.country":  "BR",
				"ro.product.locale":    "en-US",
			},
			want: "pt-BR",
		},
		{
			name: "legacy user locale includes variant",
			properties: map[string]string{
				"persist.sys.language":  "sr",
				"persist.sys.country":   "RS",
				"persist.sys.localevar": "Latn",
				"ro.product.locale":     "en-US",
			},
			want: "sr-RS-Latn",
		},
		{
			name: "legacy user locale without country",
			properties: map[string]string{
				"persist.sys.language":  "pt",
				"persist.sys.localevar": "POSIX",
				"ro.product.locale":     "en-US",
			},
			want: "pt-POSIX",
		},
		{
			name: "product locale takes precedence over product locale components",
			properties: map[string]string{
				"ro.product.locale":          "en-GB",
				"ro.product.locale.language": "fr",
				"ro.product.locale.region":   "FR",
			},
			want: "en-GB",
		},
		{
			name: "product locale components",
			properties: map[string]string{
				"ro.product.locale.language": "fr",
				"ro.product.locale.region":   "CA",
			},
			want: "fr-CA",
		},
		{
			name:       "product locale defaults",
			properties: map[string]string{},
			want:       "en-US",
		},
		{
			name: "partial product locale components use per-component defaults",
			properties: map[string]string{
				"ro.product.locale.language": "fr",
			},
			want: "fr-US",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getProperty := func(key string) string {
				return tt.properties[key]
			}
			if got := resolveAndroidLocale(getProperty); got != tt.want {
				t.Errorf("resolveAndroidLocale() = %q, want %q", got, tt.want)
			}
		})
	}
}
