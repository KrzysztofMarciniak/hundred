package core

import (
	"reflect"
	"testing"
)

func TestRoundTripAndLimit(t *testing.T) {
	v := Default()
	if err := v.Add(`12" ruler, "steel"`, "other"); err != nil {
		t.Fatal(err)
	}
	got, err := Parse(v.TOON())
	if err != nil || !reflect.DeepEqual(got, v) {
		t.Fatal(got, err)
	}
	if len(v.Unmet()) != 0 {
		t.Fatal(v.Unmet())
	}
	v.Limit = v.Count()
	if v.Add("x", "other") == nil {
		t.Fatal("limit ignored")
	}
}
