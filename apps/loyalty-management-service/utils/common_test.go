package utils_test

import (
	"oolio/loyalty-management-service/utils"
	"reflect"
	"testing"
)

func TestMapArrayToString(t *testing.T) {
	type TestObj struct {
		Name string
	}
	input := []TestObj{
		{
			Name: "Foo",
		}, {
			Name: "Bar",
		},
	}
	out := utils.Map(input, func(obj TestObj) string { return obj.Name })
	if !reflect.DeepEqual(out, []string{"Foo", "Bar"}) {
		t.Error("Failed to convert array of objects to array of string")
	}
}
