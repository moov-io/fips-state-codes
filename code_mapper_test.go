// Licensed to The Moov Authors under one or more contributor
// license agreements. See the NOTICE file distributed with
// this work for additional information regarding copyright
// ownership. The Moov Authors licenses this file to you under
// the Apache License, Version 2.0 (the "License"); you may
// not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package fips_state_codes_test

import (
	"testing"

	fips_state_codes "github.com/moov-io/fips-state-codes"
	"github.com/stretchr/testify/require"
)

func TestFIPSCodeFromStateCode(t *testing.T) {
	result, err := fips_state_codes.FIPSCodeFromStateCode("IL")
	require.NoError(t, err)
	require.Equal(t, "17", result)
}

func TestFIPSCodeFromStateCode_ErrorsOnUnknownStateCode(t *testing.T) {
	inputCode := "ZZ"
	result, err := fips_state_codes.FIPSCodeFromStateCode(inputCode)
	require.Equal(t, "", result)
	require.EqualError(t, err, "unknown state code: "+inputCode)
}

func TestStateCodeFromFIPSCode(t *testing.T) {
	result, err := fips_state_codes.StateCodeFromFIPSCode("17")
	require.NoError(t, err)
	require.Equal(t, "IL", result)
}

func TestStateCodeFromFIPSCode_ErrorsOnUnknownStateCode(t *testing.T) {
	inputCode := "ZZ"
	result, err := fips_state_codes.StateCodeFromFIPSCode(inputCode)
	require.Equal(t, "", result)
	require.EqualError(t, err, "unknown fips code: "+inputCode)
}

func TestFIPSCodeFromStateCode_WrapsErrUnknownCode(t *testing.T) {
	result, err := fips_state_codes.FIPSCodeFromStateCode("ZZ")
	require.Equal(t, "", result)
	require.EqualError(t, err, "unknown state code: ZZ")
	require.ErrorIs(t, err, fips_state_codes.ErrUnknownCode)
}

func TestFIPSCodeFromStateCode_RequiresExactMatch(t *testing.T) {
	for _, input := range []string{"il", " IL", "", "AA", "AE", "AP"} {
		result, err := fips_state_codes.FIPSCodeFromStateCode(input)
		require.Equal(t, "", result, input)
		require.EqualError(t, err, "unknown state code: "+input, input)
		require.ErrorIs(t, err, fips_state_codes.ErrUnknownCode, input)
	}
}

func TestStateCodeFromFIPSCode_WrapsErrUnknownCode(t *testing.T) {
	result, err := fips_state_codes.StateCodeFromFIPSCode("ZZ")
	require.Equal(t, "", result)
	require.EqualError(t, err, "unknown fips code: ZZ")
	require.ErrorIs(t, err, fips_state_codes.ErrUnknownCode)
}

func TestStateCodeFromFIPSCode_RequiresExactMatch(t *testing.T) {
	for _, input := range []string{"7", "017", " 17", ""} {
		result, err := fips_state_codes.StateCodeFromFIPSCode(input)
		require.Equal(t, "", result, input)
		require.EqualError(t, err, "unknown fips code: "+input, input)
		require.ErrorIs(t, err, fips_state_codes.ErrUnknownCode, input)
	}
}

func TestOutlyingAreaCodes(t *testing.T) {
	code, err := fips_state_codes.FIPSCodeFromStateCode("DC")
	require.NoError(t, err)
	require.Equal(t, "11", code)

	code, err = fips_state_codes.FIPSCodeFromStateCode("PR")
	require.NoError(t, err)
	require.Equal(t, "72", code)

	code, err = fips_state_codes.FIPSCodeFromStateCode("UM")
	require.NoError(t, err)
	require.Equal(t, "74", code)

	state, err := fips_state_codes.StateCodeFromFIPSCode("11")
	require.NoError(t, err)
	require.Equal(t, "DC", state)
}
