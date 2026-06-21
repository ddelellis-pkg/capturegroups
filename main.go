package capturegroups
import (
	"regexp"
)

func CaptureNamedGroup(r *regexp.Regexp, s string, name string) (string) {
	var (
		matches []string
		index int
	)
	if matches = r.FindStringSubmatch(s); len(matches) < 1 {
		return ""
	}
	if index = r.SubexpIndex(name); index < 0 {
		return ""
	}

	return matches[index]
}
