package repositories_test

import (
	"oolio/loyalty-management-service/repositories"
	"regexp"
	"testing"
	"time"
)

func TestGenerateUniqueCode(t *testing.T) {
	beforeTest := time.Now().UnixMicro()
	code := repositories.GenerateUniqueCode()
	t.Logf("Time taken to generate: %.02fms", float32(time.Now().UnixMicro()-beforeTest)/float32(1000))
	format := regexp.MustCompile("^LY([0-9]{10})$")
	if !format.MatchString(code) {
		t.Error("generated string does not match the format of ^LY([0-9]{10})$")
	}
}
