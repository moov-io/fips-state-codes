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

// Package fips_state_codes maps USPS state codes to FIPS state codes and back.
//
// The module path is github.com/moov-io/fips-state-codes. The package name is
// fips_state_codes. You can import the package with an alias:
//
//	import fips "github.com/moov-io/fips-state-codes"
//
// FIPSCodeFromStateCode and StateCodeFromFIPSCode use exact, case-sensitive
// matching. They do not trim spaces. State codes must be two uppercase letters
// (for example "IL", not "il" or " IL"). FIPS codes must be two digits with a
// leading zero when needed (for example "17" or "05", not "7" or "017").
//
// The map includes the 50 U.S. states, the District of Columbia, and the
// outlying areas AS, FM, GU, MH, MP, PW, PR, UM, and VI. The numeric codes
// follow FIPS PUB 5-2 and the later ANSI INCITS 38 assignments of the same
// codes. The USPS military "state" codes AA, AE, and AP are not included.
//
// An unknown code returns an error that wraps [ErrUnknownCode]. Use
// [errors.Is] to test for that error. The error text stays
// "unknown state code: …" or "unknown fips code: …".
package fips_state_codes
