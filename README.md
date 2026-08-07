# exchange-cli

A command-line currency converter powered by European Central Bank rates via the
[Frankfurter API](https://frankfurter.dev/). Rates are cached on disk and
re-downloaded only when the last fetch is more than an hour old. Alternatively a
fresh rates download can be triggered with `--refresh`.

## Features

- Convert an amount between any supported currencies.
- Interactive **wizard** when run without a subcommand.
- Multiple output formats: interactive **table** (Bubble Tea), **markdown**, **csv**, **json**, **plain**.
- Arithmetic **expressions** for amounts, including calculator-style percentages (e.g. `(300 + 400) - 4%`).
- Save results to a file with `--output`.
- On-disk cache that refreshes when the last download is over an hour old, with a `--refresh` override.
- Structured logging via Charm `log`.
- Shell completion support.

## Install

```sh
go build -o bin/exchange-cli .
```

Or with Make:

```sh
make build
```

## Usage

```sh
# Interactive wizard (default when no subcommand is given)
exchange-cli

# Interactive table: 100 EUR into USD, GBP and JPY
exchange-cli convert 100 --to USD,GBP,JPY

# Positional amount and target currencies
exchange-cli convert 100 USD GBP JPY

# Different base currency
exchange-cli convert 50 --from USD --to EUR,GBP

# Amount expressions with percentages
exchange-cli convert "(300 + 400) - 4%" --from EUR --to USD --format plain

# Markdown to stdout
exchange-cli convert 100 --to USD --format markdown

# Save CSV to a file
exchange-cli convert 250 --from GBP --to EUR,USD --format csv --output rates.csv

# Force a fresh download (bypass the cache)
exchange-cli convert 100 --to USD --refresh

# List supported currencies
exchange-cli currencies

# Debug logging
exchange-cli -d convert 100 --to USD --format plain
```

### Commands

| Command | Alias | Description |
| --- | --- | --- |
| *(none)* | | Launch the interactive conversion wizard |
| `convert` | `c` | Convert an amount between currencies |
| `currencies` | `ls` | List supported currency codes and names |

### Flags (`convert`)

| Flag | Alias | Default | Description |
| --- | --- | --- | --- |
| `--amount` | `-a` | `1` | Amount to convert (or pass as a positional argument) |
| `--from` | `-f` | `EUR` | Source currency code |
| `--to` | `-t` | — | Target currency codes (comma-separated or repeated) |
| `--format` | | `table` | `table`, `markdown`, `csv`, `json`, `plain` |
| `--output` | `-o` | stdout | Write output to a file (not valid with `table`) |
| `--refresh` | `-r` | `false` | Bypass the cache and fetch fresh rates |

### Global flags

| Flag | Alias | Description |
| --- | --- | --- |
| `--debug` | `-d` | Enable debug logging |

### Amount expressions

The amount can be a number or a small arithmetic expression:

- Operators: `+`, `-`, `*`, `/`, parentheses, unary minus
- Percentages follow calculator semantics:
  - `A + B%` → `A + A×B/100`
  - `A - B%` → `A − A×B/100`
  - `A * B%` → `A × (B/100)`
  - `A / B%` → `A / (B/100)`

Quote expressions that contain shell metacharacters (e.g. parentheses or `%`).

## Caching

Rates are cached per base currency under the OS cache directory. A fresh download
is triggered when the cached timestamp is more than an hour old, or whenever
`--refresh` is passed:

| Platform | Location |
| --- | --- |
| macOS | `~/Library/Caches/exchange-cli` |
| Linux | `~/.cache/exchange-cli` |
| Windows | `%LocalAppData%\exchange-cli\Cache` |

## Development

```sh
make build   # build to bin/exchange-cli
make test    # go test ./...
make vet     # go vet ./...
make fmt     # go fmt ./...
make clean   # remove bin/
```
