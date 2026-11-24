package main

import (
	"os"
	"testing"
)

func TestGetPageSize(t *testing.T) {
	testCases := map[string]struct {
		given string
		unset bool
		want  uint
	}{
		"not set":      {unset: true, want: defaultPageSize},
		"empty":        {given: "", want: defaultPageSize},
		"not a number": {given: "abc", want: defaultPageSize},
		"negative":     {given: "-1", want: defaultPageSize},
		"zero":         {given: "0", want: defaultPageSize},
		"too large":    {given: "99999999999999999999999", want: defaultPageSize},
		"happy path":   {given: "10", want: 10},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Setenv(pageSizeEnv, tc.given)
			if tc.unset {
				_ = os.Unsetenv(pageSizeEnv)
			}
			if got := getPageSize(); got != tc.want {
				t.Errorf("got: %d, want: %d", got, tc.want)
			}
		})
	}
}
