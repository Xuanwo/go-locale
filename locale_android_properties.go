package locale

// resolveAndroidLocale follows the property order used by AOSP's
// AndroidRuntime::readLocale in frameworks/base/core/jni/AndroidRuntime.cpp.
func resolveAndroidLocale(getProperty func(string) string) string {
	if locale := getProperty("persist.sys.locale"); locale != "" {
		return locale
	}

	if language := getProperty("persist.sys.language"); language != "" {
		locale := language
		if country := getProperty("persist.sys.country"); country != "" {
			locale += "-" + country
		}
		if variant := getProperty("persist.sys.localevar"); variant != "" {
			locale += "-" + variant
		}
		return locale
	}

	if locale := getProperty("ro.product.locale"); locale != "" {
		return locale
	}

	language := getProperty("ro.product.locale.language")
	if language == "" {
		language = "en"
	}
	region := getProperty("ro.product.locale.region")
	if region == "" {
		region = "US"
	}
	return language + "-" + region
}
