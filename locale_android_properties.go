package locale

// resolveAndroidLocale follows the property order used by AOSP's
// AndroidRuntime::readLocale in frameworks/base/core/jni/AndroidRuntime.cpp.
//
// It reports whether any property probe succeeded. A successful probe may
// return an empty value, which must not be treated as an unavailable property
// service.
func resolveAndroidLocale(getProperty func(string) (string, bool)) (string, bool) {
	readSucceeded := false
	read := func(key string) string {
		value, ok := getProperty(key)
		readSucceeded = readSucceeded || ok
		return value
	}

	if locale := read("persist.sys.locale"); locale != "" {
		return locale, readSucceeded
	}

	if language := read("persist.sys.language"); language != "" {
		locale := language
		if country := read("persist.sys.country"); country != "" {
			locale += "-" + country
		}
		if variant := read("persist.sys.localevar"); variant != "" {
			locale += "-" + variant
		}
		return locale, readSucceeded
	}

	if locale := read("ro.product.locale"); locale != "" {
		return locale, readSucceeded
	}

	language := read("ro.product.locale.language")
	if language == "" {
		language = "en"
	}
	region := read("ro.product.locale.region")
	if region == "" {
		region = "US"
	}
	return language + "-" + region, readSucceeded
}

// detectViaAndroidProperties converts Android locale resolution into a detector
// result. Product defaults only apply when at least one property probe
// succeeded; otherwise no locale was detected.
func detectViaAndroidProperties(getProperty func(string) (string, bool)) ([]string, error) {
	locale, readSucceeded := resolveAndroidLocale(getProperty)
	if !readSucceeded {
		return nil, &Error{"detect via getprop", ErrNotDetected}
	}
	return []string{locale}, nil
}
