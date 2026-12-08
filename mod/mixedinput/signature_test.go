package mixedinput_test

import (
	"testing"

	"github.com/Alia5/Witcher3RemasteredMixedInput/hook"
	"github.com/Alia5/Witcher3RemasteredMixedInput/pattern"
	"github.com/Alia5/Witcher3RemasteredMixedInput/testing/sigtest"
)

func TestSignatures(t *testing.T) {
	sigtest.RunCases(t, []sigtest.Case{
		// {
		// 	Name:    "SUCCESS_MouseAxisKeys",
		// 	Pattern: mixedinput.MouseAxisKeysPattern,
		// 	Err:     nil,
		// },
		// {
		// 	Name:    "SUCCESS_DeviceNameStore",
		// 	Pattern: mixedinput.DeviceNameStorePattern,
		// 	Err:     nil,
		// },
		{
			Name:    "FAIL_AmbiguousPattern",
			Pattern: pattern.MustParse("48 8B 07"),
			Err:     hook.ErrAmbiguousMatch,
		},
		{
			Name:    "FAIL_UnknownFunctionPattern",
			Pattern: pattern.MustParse("de ad be ef de ad be ef de ad be ef de ad be ef"),
			Err:     hook.ErrPatternNotFound,
		},
	})
}
