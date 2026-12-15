package main

import (
	"context"
	"errors"
	"testing"
)

func TestPolicyArgs(t *testing.T) {
	for _, tc := range []struct {
		value string
		err   error
		relax bool
	}{
		{"", errors.New("not set"), true},
		{"", nil, true},
		{"RemoteSigned", nil, true},
		{"remotesigned", nil, true},
		{"AllSigned", nil, false},
		{"Restricted", nil, false},
	} {
		if got := policyArgs(tc.value, tc.err) != nil; got != tc.relax {
			t.Errorf("policyArgs(%q, %v) relaxes=%v, want %v", tc.value, tc.err, got, tc.relax)
		}
	}
}

func TestRunOnceIdlesUntilRegistered(t *testing.T) {
	ran, err := runOnce(context.Background(), t.TempDir(), nil)
	if ran || err != nil {
		t.Fatalf("runOnce without runner.json: ran=%v err=%v", ran, err)
	}
}
