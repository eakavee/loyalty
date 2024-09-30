package utils_test

import (
	"oolio/loyalty-management-service/utils"
	"testing"
)

func TestGetConstrastYiq(t *testing.T) {
	white := utils.GetContrastYiq("#000000")
	if white != "#ffffff" {
		t.Errorf("Expecting #ffffff, received %s", white)
	}
	black := utils.GetContrastYiq("#ffffff")
	if black != "#000000" {
		t.Errorf("Expecting #000000, received %s", black)
	}
}
