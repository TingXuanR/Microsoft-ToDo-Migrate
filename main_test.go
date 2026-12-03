package main

import (
	"reflect"
	"testing"
)

func TestFilterLaunchArgs(t *testing.T) {
	in := []string{"-psn_0_123456", "-port", "8765", "-no-open", "-psn_1_99", "-auto-exit=false"}
	want := []string{"-port", "8765", "-no-open", "-auto-exit=false"}
	got := filterLaunchArgs(in)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("filterLaunchArgs(%v) = %v, want %v", in, got, want)
	}
}
