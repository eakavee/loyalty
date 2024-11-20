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

func TestMaxBy(t *testing.T) {
	type TestObj struct {
		Value int
	}
	input := []TestObj{
		{
			Value: 2,
		}, {
			Value: 1,
		}, {
			Value: 4,
		},
	}
	out := utils.MaxBy(input, func(element TestObj) float64 { return float64(element.Value) })
	if *out != 4 {
		t.Errorf("Max = %f, want 4", *out)
	}
	nilOut := utils.MaxBy(nil, func(element TestObj) float64 { return float64(element.Value) })
	if nilOut != nil {
		t.Errorf("Max = %f, want nil", *out)
	}
	nilOut = utils.MaxBy([]TestObj{}, func(element TestObj) float64 { return float64(element.Value) })
	if nilOut != nil {
		t.Errorf("Max = %f, want nil", *out)
	}
}

func TestMapBy(t *testing.T) {
	type TestObj struct {
		Id    string
		Value int
	}
	input := []TestObj{
		{
			Id:    "test1",
			Value: 2,
		}, {
			Id:    "test2",
			Value: 1,
		}, {
			Id:    "test3",
			Value: 4,
		},
	}
	out := utils.MapBy(input, func(v TestObj) string { return v.Id })
	if out == nil {
		t.Error("Expect non-nil output")
	}
	if len(out) != 3 {
		t.Errorf("Expect an array of length 3, got %d", len(out))
	}
	nilOut := utils.MapBy(nil, func(v TestObj) string { return v.Id })
	if nilOut != nil {
		t.Errorf("Expect nil, got %v", nilOut)
	}
}
