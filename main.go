package capturegroups

import (
	"regexp"
	"strconv"
)

func CaptureNamedGroup(r *regexp.Regexp, s string, name string) string {
	var (
		matches []string
		index   int
	)
	if matches = r.FindStringSubmatch(s); len(matches) < 1 {
		return ""
	}
	if index = r.SubexpIndex(name); index < 0 {
		return ""
	}

	return matches[index]
}

//vibecoded by ornith-35B with the prompt:
//please vibecode a golang function which takes a string, and a regexp pointer with capture groups, and returns a key:value map[string]string.
//if a capture group is not named, it's key should be a string with the numbered capture group it represents.
//the map that is returned should never be nil, even if the string does not match the regex

func ExtractRegexToMap(input string, re *regexp.Regexp) (result map[string]string) {
	result = make(map[string]string)

	matches := re.FindStringSubmatch(input)
	if matches == nil {
		return
	}

	subexpNames := re.SubexpNames()
	for i, value := range matches {
		if i == 0 {
			continue // Skip the full match (index 0)
		}
		var key string
		if subexpNames[i] != "" {
			key = subexpNames[i]
		} else {
			key = strconv.Itoa(i)
		}
		result[key] = value
	}

	return
}
