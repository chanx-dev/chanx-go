# Changelog

Each module has its own version and changelog, as each chanx-js package does:

| Module | Changelog |
| --- | --- |
| `go.chanx.dev/v201` | [CHANGELOG.md](https://github.com/chanx-dev/chanx-go/blob/main/CHANGELOG.md) |
| `go.chanx.dev/layers/v201` | [layers/CHANGELOG.md](https://github.com/chanx-dev/chanx-go/blob/main/layers/CHANGELOG.md) |
| `go.chanx.dev/layers/redis/v201` | [layers/redis/CHANGELOG.md](https://github.com/chanx-dev/chanx-go/blob/main/layers/redis/CHANGELOG.md) |
| `go.chanx.dev/adapters/gin/v201` | [adapters/gin/CHANGELOG.md](https://github.com/chanx-dev/chanx-go/blob/main/adapters/gin/CHANGELOG.md) |
| `go.chanx.dev/adapters/echo/v201` | [adapters/echo/CHANGELOG.md](https://github.com/chanx-dev/chanx-go/blob/main/adapters/echo/CHANGELOG.md) |
| `go.chanx.dev/adapters/fiber/v201` | [adapters/fiber/CHANGELOG.md](https://github.com/chanx-dev/chanx-go/blob/main/adapters/fiber/CHANGELOG.md) |

Every release is also on
[GitHub releases](https://github.com/chanx-dev/chanx-go/releases), tagged `v201.1.0` for the
root module and `layers/v201.1.0`, `adapters/gin/v201.1.0` for the others.

A module releases only when it changes, so versions drift apart. Each adapter requires the
core it was tested with, and Go picks the newest version any module asks for, so
`@latest` of each is always a working set:

```bash
go get go.chanx.dev/v201@latest go.chanx.dev/adapters/gin/v201@latest
```

## Versions and the chanx contract

The major version is `contract * 100 + api`: `v201.4.2` is chanx contract 2, API 1.
Packages with the same contract work together, in any language, and each module counts
its own breaking changes in the API number. [chanx.dev](https://chanx.dev/#versions) explains
the scheme.

Go puts the major in the import path: this API is `/v201`, and a breaking change would
make it `/v202`, with new import lines for everyone. That is why breaking changes are
rare here: an API is deprecated and replaced beside the old one first.

`v201.0.0` is the same code as the last `v2` release of each module. To move to it,
replace `/v2` with `/v201` in the imports of `go.chanx.dev` modules:

```bash
find . -name '*.go' -exec sed -i.bak -E 's#(go\.chanx\.dev(/[a-z/]+)?)/v2([/"])#\1/v201\3#' {} +
go get go.chanx.dev/v201@latest && go mod tidy
```
