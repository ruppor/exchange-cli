// Package cli wires the command-line interface together.
package cli

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/N729584/exchange-cli/internal/api"
	"github.com/N729584/exchange-cli/internal/cache"
	"github.com/N729584/exchange-cli/internal/convert"
	"github.com/N729584/exchange-cli/internal/expr"
	"github.com/N729584/exchange-cli/internal/format"
	"github.com/N729584/exchange-cli/internal/tui"
	"github.com/charmbracelet/log"
	"github.com/urfave/cli/v3"
)

// app carries shared dependencies across command actions.
type app struct {
	logger *log.Logger
}

// NewCommand builds the root urfave/cli command.
func NewCommand() *cli.Command {
	a := &app{
		logger: log.NewWithOptions(os.Stderr, log.Options{
			ReportTimestamp: false,
		}),
	}

	return &cli.Command{
		Name:                  "exchange-cli",
		Usage:                 "Convert currencies using European Central Bank exchange rates",
		Version:               "1.0.0",
		EnableShellCompletion: true,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "debug",
				Aliases: []string{"d"},
				Usage:   "enable debug logging",
			},
		},
		Before: func(ctx context.Context, cmd *cli.Command) (context.Context, error) {
			if cmd.Bool("debug") {
				a.logger.SetLevel(log.DebugLevel)
			}
			return ctx, nil
		},
		Action: a.runInteractive,
		Commands: []*cli.Command{
			a.convertCommand(),
			a.currenciesCommand(),
		},
	}
}

// convertCommand builds the `convert` subcommand.
func (a *app) convertCommand() *cli.Command {
	return &cli.Command{
		Name:      "convert",
		Aliases:   []string{"c"},
		Usage:     "Convert an amount from one currency into one or more others",
		ArgsUsage: "[amount] [currency...]",
		Flags: []cli.Flag{
			&cli.FloatFlag{
				Name:    "amount",
				Aliases: []string{"a"},
				Usage:   "amount to convert (can also be given as an argument)",
				Value:   1,
			},
			&cli.StringFlag{
				Name:    "from",
				Aliases: []string{"f"},
				Usage:   "source `CURRENCY` code",
				Value:   "EUR",
			},
			&cli.StringSliceFlag{
				Name:    "to",
				Aliases: []string{"t"},
				Usage:   "target `CURRENCY` codes (comma-separated or repeated)",
			},
			&cli.StringFlag{
				Name:  "format",
				Usage: "output format: table, markdown, csv, json, plain",
				Value: string(format.Table),
			},
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "write output to `FILE` instead of stdout",
			},
			&cli.BoolFlag{
				Name:    "refresh",
				Aliases: []string{"r"},
				Usage:   "force a fresh download instead of using the daily cache",
			},
		},
		Action: a.runConvert,
	}
}

// currenciesCommand builds the `currencies` subcommand.
func (a *app) currenciesCommand() *cli.Command {
	return &cli.Command{
		Name:    "currencies",
		Aliases: []string{"ls"},
		Usage:   "List supported currencies",
		Action:  a.runCurrencies,
	}
}

// runInteractive launches the step-by-step conversion wizard used when the
// program is invoked without a subcommand.
func (a *app) runInteractive(ctx context.Context, cmd *cli.Command) error {
	svc, err := a.service()
	if err != nil {
		return err
	}

	// The wizard fetches rates once the source currency is chosen; the service
	// performs the standard freshness check and downloads when necessary.
	fetch := func(ctx context.Context, base string) (*api.Rates, error) {
		return svc.Rates(ctx, base, false)
	}

	res, ok, err := tui.RunWizard(ctx, fetch)
	if err != nil {
		return err
	}
	if !ok {
		return nil // user aborted
	}

	conversions, err := convert.Convert(res.Rates, res.Amount, res.Targets)
	if err != nil {
		return err
	}

	outFormat, err := format.Parse(res.Format)
	if err != nil {
		return err
	}

	if outFormat == format.Table {
		return tui.Run(conversions, res.Rates.FetchedAt)
	}
	return format.Render(os.Stdout, conversions, outFormat)
}

func (a *app) runConvert(ctx context.Context, cmd *cli.Command) error {
	amount := cmd.Float("amount")
	args := cmd.Args().Slice()

	// The first positional argument is treated as the amount when it parses as
	// a number; any remaining arguments are additional target currencies. This
	// allows forms like `convert 100 usd eur` and `convert 100 -t usd, eur`
	// (where the shell splits "usd," and "eur" into separate arguments).
	var extraTargets []string
	if len(args) > 0 {
		if parsed, err := parseAmount(args[0]); err == nil {
			amount = parsed
			extraTargets = args[1:]
		} else {
			extraTargets = args
		}
	}

	from := strings.ToUpper(strings.TrimSpace(cmd.String("from")))
	targets := expandCodes(append(cmd.StringSlice("to"), extraTargets...))
	if len(targets) == 0 {
		return fmt.Errorf("at least one target currency is required (use --to or positional currency codes)")
	}

	outFormat, err := format.Parse(cmd.String("format"))
	if err != nil {
		return err
	}

	outputPath := cmd.String("output")
	if outFormat == format.Table && outputPath != "" {
		return fmt.Errorf("the table format is interactive and cannot be saved; use markdown, csv, json or plain with --output")
	}

	svc, err := a.service()
	if err != nil {
		return err
	}

	rates, err := svc.Rates(ctx, from, cmd.Bool("refresh"))
	if err != nil {
		return err
	}

	conversions, err := convert.Convert(rates, amount, targets)
	if err != nil {
		return err
	}

	if outFormat == format.Table {
		return tui.Run(conversions, rates.FetchedAt)
	}

	if outputPath != "" {
		file, err := os.Create(outputPath)
		if err != nil {
			return fmt.Errorf("create output file: %w", err)
		}
		defer file.Close()

		if err := format.Render(file, conversions, outFormat); err != nil {
			return err
		}
		a.logger.Info("saved conversions", "file", outputPath, "format", outFormat)
		return nil
	}

	return format.Render(os.Stdout, conversions, outFormat)
}

func (a *app) runCurrencies(ctx context.Context, cmd *cli.Command) error {
	client := api.NewClient()
	currencies, err := client.FetchCurrencies(ctx)
	if err != nil {
		return err
	}

	sort.Slice(currencies, func(i, j int) bool {
		return currencies[i].Code < currencies[j].Code
	})
	for _, c := range currencies {
		fmt.Printf("%s\t%s\n", c.Code, c.Name)
	}
	return nil
}

// service constructs a convert.Service backed by the API client and cache.
func (a *app) service() (*convert.Service, error) {
	store, err := cache.New()
	if err != nil {
		return nil, err
	}
	return convert.NewService(api.NewClient(), store, a.logger), nil
}

// parseAmount evaluates a positional amount, supporting arithmetic expressions
// such as "(300 + 400) - 4%".
func parseAmount(s string) (float64, error) {
	v, err := expr.Eval(s)
	if err != nil {
		return 0, fmt.Errorf("invalid amount %q: %w", s, err)
	}
	return v, nil
}

// expandCodes normalizes and splits comma-separated currency codes.
func expandCodes(values []string) []string {
	seen := make(map[string]struct{})
	out := make([]string, 0, len(values))
	for _, v := range values {
		for _, part := range strings.Split(v, ",") {
			code := strings.ToUpper(strings.TrimSpace(part))
			if code == "" {
				continue
			}
			if _, ok := seen[code]; ok {
				continue
			}
			seen[code] = struct{}{}
			out = append(out, code)
		}
	}
	return out
}
