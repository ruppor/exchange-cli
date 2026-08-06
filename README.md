# exchange-cli

A command-line currency converter powered by European Central Bank rates via the
[Frankfurter API](https://frankfurter.dev/). Rates are downloaded at most once per
day and cached locally.

## Features

- Convert an amount between any supported currencies.
- Multiple output formats: interactive **table** (Bubble Tea), **markdown**, **csv**, **json**, **plain**.
- Save results to a file with `--output`.
- Daily on-disk cache with a `--refresh` override.
- Structured logging via Charm `log`.

## Install

```sh
go build -o bin/exchange-cli .
```

## Usage

```sh
# Interactive table (default): 100 EUR into USD, GBP and JPY
exchange-cli convert 100 --to USD,GBP,JPY

# Different base currency
exchange-cli convert 50 --from USD --to EUR,GBP

# Markdown to stdout
exchange-cli convert 100 --to USD --format markdown

# Save CSV to a file
exchange-cli convert 250 --from GBP --to EUR,USD --format csv --output rates.csv

# Force a fresh download (bypass the daily cache)
exchange-cli convert 100 --to USD --refresh

# List supported currencies
exchange-cli currencies

# Verbose (debug) logging
exchange-cli -v convert 100 --to USD --format plain
```

### Flags (`convert`)

| Flag | Alias | Default | Description |
| --- | --- | --- | --- |
| `--amount` | `-a` | `1` | Amount to convert (or pass as a positional argument) |
| `--from` | `-f` | `EUR` | Source currency code |
| `--to` | `-t` | — | Target currency codes (comma-separated or repeated) |
| `--format` | | `table` | `table`, `markdown`, `csv`, `json`, `plain` |
| `--output` | `-o` | stdout | Write output to a file (not valid with `table`) |
| `--refresh` | | `false` | Bypass the daily cache |

## Caching

Rates are cached per base currency under the OS cache directory
(`~/Library/Caches/exchange-cli` on macOS) and reused until the local date changes
or `--refresh` is passed.

## Development

```sh
go test ./...
go vet ./...
```
