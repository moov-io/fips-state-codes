# Contributing

Thank you for your interest in fips-state-codes.

Please read the [Code of Conduct](CODE_OF_CONDUCT.md) before you contribute.

## Development

Applications that use this library require Go 1.19 or newer. The `go` directive in `go.mod` specifies this version.

Contributors require the Go version that the `toolchain` directive in `go.mod` specifies. Go 1.21 and newer download the specified toolchain automatically when the local Go version is older and `GOTOOLCHAIN` is `auto` (the default). Go 1.19 and Go 1.20 cannot parse the `go.mod` file in a clone of this repository (`unknown directive: toolchain`).

```sh
git clone https://github.com/moov-io/fips-state-codes.git
cd fips-state-codes
go test ./...
```

On Linux and macOS, `make check` downloads [`lint-project.sh`](https://github.com/moov-io/infra/blob/master/go/lint-project.sh) from moov-io/infra and runs it. To run `make check` on Linux and macOS, install `wget`. Also install a C compiler, such as `gcc`, for the race detector. If `CGO_ENABLED=0`, the script does not use the race detector. The script requires 100% test coverage. On Windows, `make check` runs `go test ./...`.

Send changes as a pull request against `master`. Include tests for any behavior change.

For general Moov contribution guidance, see the [Moov contributing guide](https://github.com/moov-io/ach/blob/master/CONTRIBUTING.md).
