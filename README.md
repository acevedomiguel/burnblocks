# Burn Blocks

**Shared, read-only Go libraries and a CLI for Kimi Code, OpenRouter, and
DeepSeek usage, credits, and estimated runway.**

Burn Blocks is the single home for the provider logic behind the Kimi Code,
OpenRouter and DeepSeek providers.
[DashBurn](https://github.com/acevedomiguel/dashburn) is the terminal UI for
these packages.

> Burn Blocks only reads data. It sends no inference requests, makes no
> purchases, and never creates, rotates, or revokes credentials.

![The burnblocks CLI showing a Kimi Code report and an OpenRouter report](assets-src/terminal-demo.png)

*Synthetic example data, no real account figures.*

## Packages

| Package | Purpose |
| --- | --- |
| [`openrouter`](./openrouter) | OpenRouter credits, key limits, spend analytics, and credit runway. |
| [`kimi`](./kimi) | Kimi Code membership quotas and runway. |
| [`deepseek`](./deepseek) | DeepSeek account balance, per currency, with no runway. |

All three are libraries only. Callers supply credentials, HTTP clients, clocks,
and any prior state explicitly; the packages never read the environment, keyring,
or a cache implicitly, and never write to stdout or stderr.

## Status

The provider engines live here, together with the `burnblocks` command that
reports Kimi and OpenRouter from the terminal. `kimi` exposes the usage source,
snapshot and runway state, schema-1 JSON, the caller-owned cache, configuration,
and credential helpers. `openrouter` exposes the read-only API boundary, snapshot
fetch, schema-2 JSON, the aggregate-only cache, configuration, and credential
helpers. `deepseek` exposes the read-only balance boundary, snapshot fetch, its
own schema-1 JSON, configuration paths, and credential helpers. Each carries its
original synthetic test suite and an external consumer check, and DashBurn
consumes these packages. The `deepseek` package has no `burnblocks` subcommand
yet; that and a DashBurn provider are separate follow-ups.

## Requirements

The Homebrew cask and the prebuilt archives need no toolchain. Building from
source, or embedding the libraries, needs:

- Go 1.26.0 or newer (`go.mod` declares the minimum).
- Node.js as pinned in `.nvmrc`, only for release tooling.

## Installation

### Homebrew (macOS and Linux)

```bash
brew tap acevedomiguel/burnblocks
brew install --cask burnblocks
burnblocks --version
```

Upgrades arrive through the same tap:

```bash
brew update
brew upgrade --cask burnblocks
```

The cask downloads a prebuilt binary rather than compiling from source. That
binary is not notarized by Apple, so the cask clears the macOS quarantine flag
after staging; without that step Gatekeeper would kill the binary on first run.
The tap is a third-party tap, so Homebrew asks you to trust it once:

```bash
brew trust --tap acevedomiguel/burnblocks
```

### Go

The command:

```bash
go install github.com/acevedomiguel/burnblocks/cmd/burnblocks@latest
```

The libraries, for embedding either engine in your own program:

```bash
go get github.com/acevedomiguel/burnblocks/kimi
go get github.com/acevedomiguel/burnblocks/openrouter
go get github.com/acevedomiguel/burnblocks/deepseek
```

### Prebuilt binaries

Every release publishes Linux, macOS, and Windows archives plus a `checksums.txt`
file on the GitHub Releases page. Verify a download with:

```bash
sha256sum -c checksums.txt --ignore-missing
```

### From source

```bash
git clone https://github.com/acevedomiguel/burnblocks.git
cd burnblocks
make build
./burnblocks --version
```

## Development

```bash
make build     # build ./cmd/burnblocks into ./burnblocks
make test      # go test ./...
make check     # fmt + vet + test
make snapshot  # local GoReleaser snapshot
```

## Usage

Each subcommand performs one read-only check. By default it prints a concise
text report; `--json` prints the provider's versioned document instead — schema 1
for Kimi, schema 2 for OpenRouter — and neither starts a terminal UI.

`burnblocks demo` prints both reports on synthetic data, so it works before any
credential is configured and never touches a configuration file, a cache, or the
network. It is the source of the screenshot above and of the project site's
preview.

```console
$ burnblocks demo
Kimi Code — https://api.kimi.com/coding/v1
...
```

```console
$ burnblocks kimi
Kimi Code — https://api.kimi.com/coding/v1

  limit_5h
    used      25%
    resets    in 4h 0m (2026-11-26 16:00 UTC)
    runway    3h 0m · window_average · depletes 2026-11-26 15:00

  limit_7d
    used      not reported

  limit_month_total
    used      not reported

  limit_month_code
    used      not reported

  updated    2026-11-26 12:00 UTC
```

```console
$ burnblocks openrouter
OpenRouter — https://openrouter.ai/api/v1

  credits    $87.50 remaining of $100.00 purchased ($12.50 used)
  last 30d  $3.00 spent · 1.5M tokens · 72 requests
  runway     875d 0h · low confidence · depletes 2029-04-19
  key        no regular API key configured

  updated    2026-11-26 12:00 UTC
```

`--json` prints the provider's own versioned document on stdout instead of the
text report:

```console
$ burnblocks kimi --json
{
  "schema_version": 1,
  "generated_at": "2026-11-26T12:00:00Z",
  "cached": false,
  "cache_age_seconds": 0,
  "source": {
    "api_base": "https://api.kimi.com/coding/v1",
    "endpoint": "/usages"
  },
  ...
}

$ burnblocks openrouter --json
{
  "schema_version": 2,
  "generated_at": "2026-11-26T12:00:00Z",
  "cached": false,
  "account": {
    "total_credits": 100,
    "total_usage": 12.5,
    "remaining": 87.5
  },
  ...
}
```

`--no-cache` runs the check without reading or writing the local cache, so a
failed read has nothing to fall back to and exits non-zero:

```console
$ burnblocks kimi --no-cache
burnblocks: provider unavailable
$ echo $?
1
```

> The figures above are synthetic and match the runnable examples in
> `cmd/burnblocks/example_test.go`, which `go test` checks. A real run shows your
> own account.

| Flag | Effect |
| --- | --- |
| `--json` | Emit one provider JSON snapshot on stdout |
| `--config <path>` | Use an explicit configuration file |
| `--no-cache` | Do not read or write the local cache |

Exit codes are `0` success, `1` runtime or API failure, `2` usage error, and `3`
missing credentials. JSON goes to stdout and diagnostics go to stderr.

The command resolves credentials from the environment, the OS keyring, then a
permission-restricted fallback file — `KIMI_TOKEN` and `OPENROUTER_MANAGEMENT_KEY`
(or the optional `OPENROUTER_API_KEY`) — so it adds no credential store of its
own. The names used by earlier releases still work. Kimi reports ratios and
OpenRouter reports US dollars; the two are never totalled together. The
`deepseek` library resolves `DEEPSEEK_API_KEY`, then the `deepseek` keyring
entry, then a permission-restricted fallback file, and reports a balance per
currency (`CNY` or `USD`) that is never summed with another currency or with
OpenRouter's dollars.

### Storage locations

Non-secret configuration, the cache, and the credential fallback files live
under the platform user directories. Kimi Code and OpenRouter use a
`burnblocks` namespace; DeepSeek keeps its existing `deepseek` directory:

| Provider | Configuration | Cache | Credential fallback | Keyring service |
| --- | --- | --- | --- | --- |
| Kimi Code | `<config>/burnblocks/kimi/config.yaml` | `<cache>/burnblocks/kimi/state.json` | `<config>/burnblocks/kimi/token` | `burnblocks/kimi` |
| OpenRouter | `<config>/burnblocks/openrouter/config.yaml` | `<cache>/burnblocks/openrouter/snapshot.json` | `<config>/burnblocks/openrouter/management-token`, `api-key` | `burnblocks/openrouter` |
| DeepSeek | — (no config file) | — | `<config>/deepseek/api-key` | `deepseek` |

`<config>` is `$XDG_CONFIG_HOME` or the platform user config directory
(`~/Library/Application Support` on macOS, `%AppData%` on Windows, `~/.config`
on Linux); `<cache>` is `$XDG_CACHE_HOME` or the platform cache directory. The
DeepSeek locations are unchanged.

An earlier release stored the Kimi Code files under `kimiburn` and the OpenRouter
files under `routeburn`, with the matching keyring service names. Those
locations are still read as a fallback, so an existing setup keeps working after
an upgrade, but nothing is written there any more: a save writes only the new
location and clears the superseded one, and `logout` clears both.

> DeepSeek has no read-only keys: the same key can also call models. Burn Blocks
> still only ever reads the balance; it never sends inference requests with it.

## Security

Credentials are never logged, never written to the config file or a cache, and
never appear in `--json` output. See [SECURITY.md](./SECURITY.md).

## Release

Merging a Conventional Commit into `main` is the only release action;
automation computes the version, tags it, publishes binaries, and updates the
Homebrew tap. See [CONTRIBUTING.md](./CONTRIBUTING.md).

## License

MIT. See [LICENSE](./LICENSE).
