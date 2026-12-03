[![Moov Banner Logo](https://user-images.githubusercontent.com/20115216/104214617-885b3c80-53ec-11eb-8ce0-9fc745fb5bfc.png)](https://github.com/moov-io)

[![GoDoc](https://pkg.go.dev/badge/github.com/moov-io/fips-state-codes.svg)](https://pkg.go.dev/github.com/moov-io/fips-state-codes)
[![Build Status](https://github.com/moov-io/fips-state-codes/workflows/Go/badge.svg)](https://github.com/moov-io/fips-state-codes/actions)
[![Coverage Status](https://codecov.io/gh/moov-io/fips-state-codes/branch/master/graph/badge.svg)](https://codecov.io/gh/moov-io/fips-state-codes)
[![Go Report Card](https://goreportcard.com/badge/github.com/moov-io/fips-state-codes)](https://goreportcard.com/report/github.com/moov-io/fips-state-codes)
[![Repo Size](https://img.shields.io/github/languages/code-size/moov-io/fips-state-codes?label=project%20size)](https://github.com/moov-io/fips-state-codes)
[![Apache 2 License](https://img.shields.io/badge/license-Apache2-blue.svg)](https://raw.githubusercontent.com/moov-io/fips-state-codes/master/LICENSE)
[![Slack Channel](https://slack.moov.io/badge.svg?bg=e01563&fgColor=fffff)](https://slack.moov.io/)
[![GitHub Stars](https://img.shields.io/github/stars/moov-io/fips-state-codes)](https://github.com/moov-io/fips-state-codes)
[![X](https://img.shields.io/badge/X-follow%20%40moov-black)](https://x.com/moov)

# moov-io/fips-state-codes
Moov's mission is to give developers an easy way to create and integrate bank processing into their own software products. Our open source projects are each focused on solving a single responsibility in financial services and designed around performance, scalability, and ease of use.

fips-state-codes maps standard US two-letter state codes to two-digit FIPS state codes and back.

## Project Status

fips-state-codes is included in multiple open-source projects Moov offers and is used in production environments. Please star the project if you are interested in its progress. If you find a bug, please open an issue or a pull request. Thanks!

## Install

This project uses [Go Modules](https://go.dev/blog/using-go-modules) and Go 1.19 or newer. See [Golang's install instructions](https://go.dev/doc/install) for help setting up Go.

The hyphenated module path exports the package name `fips_state_codes`.

```
go get github.com/moov-io/fips-state-codes@latest
```

Use a [tagged release](https://github.com/moov-io/fips-state-codes/releases/latest) in production.

## Usage

`FIPSCodeFromStateCode` translates a USPS state code to a FIPS state code. `StateCodeFromFIPSCode` does the reverse.

Lookups are exact and case-sensitive. The functions do not trim spaces. State codes must be two uppercase letters (for example `IL`, not `il` or ` IL`). FIPS codes must be two digits with a leading zero when needed (for example `17` or `05`, not `7` or `017`).

An unknown code returns an error that wraps `ErrUnknownCode`. Use `errors.Is` to test for that error.

```go
package main

import (
	"fmt"

	fips "github.com/moov-io/fips-state-codes"
)

func main() {
	fipsStateCode, err := fips.FIPSCodeFromStateCode("IL")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(fipsStateCode) // 17

	stateCode, err := fips.StateCodeFromFIPSCode("17")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(stateCode) // IL
}
```

You can also import the package without an alias and call `fips_state_codes.FIPSCodeFromStateCode`.

Runnable examples are in [example_test.go](example_test.go).

## Supported codes

The library includes:

- The 50 U.S. states
- The District of Columbia (DC, 11)
- Outlying areas: American Samoa (AS, 60), Federated States of Micronesia (FM, 64), Guam (GU, 66), Marshall Islands (MH, 68), Northern Mariana Islands (MP, 69), Palau (PW, 70), Puerto Rico (PR, 72), U.S. Minor Outlying Islands (UM, 74), and U.S. Virgin Islands (VI, 78)

The numeric codes follow [FIPS PUB 5-2](https://nvlpubs.nist.gov/nistpubs/Legacy/FIPS/fipspub5-2.pdf) and the later [ANSI INCITS 38](https://www.census.gov/library/reference/code-lists/ansi.html) assignments of the same codes.

The library does not include the USPS military "state" codes AA, AE, and AP (Armed Forces Americas, Europe, and Pacific). Those inputs return an error.

## Getting help

channel | info
 ------- | -------
X [@moov](https://x.com/moov)	| Follow Moov.io on X for project updates. You can also send questions or share articles.
[GitHub Issue](https://github.com/moov-io/fips-state-codes/issues/new) | If you are able to reproduce a problem please open a GitHub Issue under the specific project that caused the error.
[moov-io slack](https://slack.moov.io/) | Join our slack channel to have an interactive discussion about the development of the project.

## Supported and tested platforms

- 64-bit Linux (Ubuntu, Debian), macOS, and Windows

On Linux and macOS, `make check` downloads the lint script and runs it. On Windows, `make check` runs `go test ./...`.

## Contributing

Yes please! Please review our [Contributing guide](CONTRIBUTING.md) and [Code of Conduct](CODE_OF_CONDUCT.md) to get started. Check out our [issues for first time contributors](https://github.com/moov-io/fips-state-codes/contribute) for something to help out with.

This project uses [Go Modules](https://go.dev/blog/using-go-modules) and Go 1.19 or newer. See [Golang's install instructions](https://go.dev/doc/install) for help setting up Go. You can download the source code and we offer [tagged and released versions](https://github.com/moov-io/fips-state-codes/releases/latest) as well. We highly recommend you use a tagged release for production.

## License

Apache License 2.0 - See [LICENSE](LICENSE) for details.
