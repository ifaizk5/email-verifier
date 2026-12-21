// Command email-verifier checks email addresses without sending any email.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/ifaizk5/email-verifier/internal/report"
	"github.com/ifaizk5/email-verifier/internal/verify"
)

const (
	exitFailure = 1
	exitUsage   = 2
)

// version is replaced at build time with the release tag.
var version = "dev"

type options struct {
	config      verify.Config
	workers     int
	format      string
	showVersion bool
	inputPath   string
	addresses   []string
}

func main() {
	opts, err := parseOptions(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		os.Exit(exitUsage)
	}
	if opts.showVersion {
		fmt.Printf("email-verifier %s (rules %s)\n", version, verify.RulesVersion)
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, opts, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(exitFailure)
	}
}

func parseOptions(args []string) (options, error) {
	var opts options
	flags := flag.NewFlagSet("email-verifier", flag.ContinueOnError)
	flags.StringVar(&opts.config.Helo, "helo", "", "this computer's hostname (default: detected)")
	flags.StringVar(&opts.config.Sender, "from", "", "a mailbox to use as the sender (default: none needed)")
	flags.BoolVar(&opts.config.Fast, "fast", false, "check syntax and DNS only; works without port 25")
	flags.IntVar(&opts.config.PerProvider, "per-provider", 1, "connections allowed to one mail provider")
	flags.IntVar(&opts.workers, "workers", verify.DefaultWorkers, "addresses checked at the same time")
	flags.StringVar(&opts.format, "format", "text", "output format: text, json or csv")
	flags.StringVar(&opts.inputPath, "file", "", "read one address per line from a file, or - for standard input")
	flags.BoolVar(&opts.showVersion, "version", false, "print the version")
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "Usage: email-verifier [options] address...")
		flags.PrintDefaults()
	}
	err := flags.Parse(args)
	opts.addresses = flags.Args()
	return opts, err
}

func run(ctx context.Context, opts options, output io.Writer) error {
	if opts.workers < 1 {
		return errors.New("workers must be at least 1")
	}
	addresses, err := collectAddresses(opts)
	if err != nil {
		return err
	}
	if len(addresses) == 0 {
		return errors.New("no addresses given; run with -help for usage")
	}
	verifier, err := verify.New(completeConfig(ctx, opts.config))
	if err != nil {
		return err
	}
	write, err := report.New(opts.format, output)
	if err != nil {
		return err
	}
	unreachable := 0
	err = verifier.CheckAll(ctx, addresses, opts.workers, func(result verify.Result) error {
		if result.Reason == verify.ReasonConnectionFailed {
			unreachable++
		}
		return write(result)
	})
	if unreachable == len(addresses) {
		fmt.Fprintln(os.Stderr, "note: no mail server could be reached; this network may block outbound port 25")
	}
	return err
}

// completeConfig detects whatever the user did not set, and says when only quick checks can work.
func completeConfig(ctx context.Context, config verify.Config) verify.Config {
	if config.Fast || config.Helo != "" {
		return config
	}
	completed := verify.DetectNetwork(ctx).Complete(config)
	if completed.Fast {
		fmt.Fprintln(os.Stderr, "note: this network blocks mail servers (port 25), so mailboxes were not checked")
	}
	return completed
}

func collectAddresses(opts options) ([]string, error) {
	if opts.inputPath == "" {
		return opts.addresses, nil
	}
	input := os.Stdin
	if opts.inputPath != "-" {
		file, err := os.Open(opts.inputPath)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		input = file
	}
	fromFile, err := verify.ReadAddresses(input)
	return append(opts.addresses, fromFile...), err
}
