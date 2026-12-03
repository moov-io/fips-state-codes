# Contributing

Thank you for your interest in fips-state-codes.

Please read the [Code of Conduct](CODE_OF_CONDUCT.md) before you contribute.

## Development

This module requires Go 1.19 or newer.

```sh
git clone https://github.com/moov-io/fips-state-codes.git
cd fips-state-codes
go test ./...
```

On Linux and macOS, `make check` downloads [`lint-project.sh`](https://github.com/moov-io/infra/blob/master/go/lint-project.sh) from moov-io/infra and runs it. The script requires 100% test coverage. On Windows, `make check` runs `go test ./...`.

Send changes as a pull request against `master`. Include tests for any behavior change.

For general Moov contribution guidance, see the [Moov contributing guide](https://github.com/moov-io/ach/blob/master/CONTRIBUTING.md).
