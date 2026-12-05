package container

import "regexp"

var validProjectNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func IsValidProjectName(s string) bool {
	return validProjectNamePattern.MatchString(s)
}
