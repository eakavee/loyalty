package utils

import "time"

func FormatUnixTimestamp(timestamp int64, format ...string) string {
	defaultFormat := "January 02, 2006"
	if len(format) > 0 {
		defaultFormat = format[0]
	}

	// Convert Unix timestamp (milliseconds) to seconds
	unixSeconds := timestamp / 1000
	// Create a time.Time object from the Unix timestamp in seconds
	t := time.Unix(unixSeconds, 0)

	// Format the time.Time object to your desired format
	return t.Format(defaultFormat)
}
