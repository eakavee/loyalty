package workers

import (
	"fmt"
	"os"
	"regexp"
)

func GetEventSubjectWithPrefix(event string) string {
	var output string
	prefix := os.Getenv("EVENT_PREFIX")
	if prefix == "" {
		prefix = "default"
	}
	regex := regexp.MustCompile(`(?i)^loyalty\.(.*)$`)
	if regex.MatchString(event) {
		output = regex.ReplaceAllString(event, fmt.Sprintf("Loyalty.%s.$1", prefix))
	} else {
		output = fmt.Sprintf("Loyalty.%s.%s", prefix, event)
	}
	return output
}

func GetEventScriptionGroup(group string) string {
	prefix := os.Getenv("EVENT_PREFIX")
	if prefix == "" {
		prefix = "default"
	}
	return fmt.Sprintf("%s_%s", prefix, group)
}
