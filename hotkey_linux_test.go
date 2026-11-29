package main

import (
	"reflect"
	"testing"
)

func TestParseStrv(t *testing.T) {
	cases := map[string][]string{
		"@as []":  nil,
		"[]":      nil,
		"['/a/']": {"/a/"},
		"['/org/x/custom0/', '/org/x/lg-monitor-switch/']": {"/org/x/custom0/", "/org/x/lg-monitor-switch/"},
	}
	for in, want := range cases {
		if got := parseStrv(in); !reflect.DeepEqual(got, want) {
			t.Errorf("parseStrv(%q) = %q, quer %q", in, got, want)
		}
	}
	if got := formatStrv([]string{"/a/", "/b/"}); got != "['/a/', '/b/']" {
		t.Errorf("formatStrv = %s", got)
	}
}
