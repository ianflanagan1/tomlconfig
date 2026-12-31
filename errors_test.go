package tomlconfig_test

import (
	"errors"
	"testing"

	"github.com/ianflanagan1/tomlconfig"
)

// Constants, so this file compiles only while no code can assign them.
const (
	missingKey  = tomlconfig.ErrMissingKey
	wrongType   = tomlconfig.ErrWrongType
	unknownKey  = tomlconfig.ErrUnknownKey
	optionalKey = tomlconfig.ErrOptionalKey
	invalidDate = tomlconfig.ErrInvalidDate
)

func TestEachSentinelErrorMatchesOnlyItself(t *testing.T) {
	sentinels := []error{missingKey, wrongType, unknownKey, optionalKey, invalidDate}
	for i, err := range sentinels {
		for j, target := range sentinels {
			if got, want := errors.Is(err, target), i == j; got != want {
				t.Errorf("errors.Is(%q, %q) = %t, want %t", err, target, got, want)
			}
		}
	}
}
