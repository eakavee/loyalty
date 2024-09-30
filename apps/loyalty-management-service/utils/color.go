package utils

import (
	"strconv"
)

func GetContrastYiq(colorStr string) string {
	r, _ := strconv.ParseInt(colorStr[1:3], 16, 32)
	g, _ := strconv.ParseInt(colorStr[3:5], 16, 32)
	b, _ := strconv.ParseInt(colorStr[5:], 16, 32)
	yiq := (r*299 + g*587 + b*114) / 1000
	if yiq >= 180 {
		return "#000000"
	}
	return "#ffffff"
}
