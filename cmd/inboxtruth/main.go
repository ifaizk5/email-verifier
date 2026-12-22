// Command inboxtruth checks email addresses without sending any email.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"

	"github.com/ifaizk5/inboxtruth/internal/report"
	"github.com/ifaizk5/inboxtruth/internal/tunnel"
	"github.com/ifaizk5/inboxtruth/internal/verify"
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
	server      string
	retry       bool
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
		fmt.Printf("inboxtruth %s (rules %s)\n", version, verify.RulesVersion)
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
	flags := flag.NewFlagSet("inboxtruth", flag.ContinueOnError)
	flags.StringVar(&opts.config.Helo, "helo", "", "this computer's hostname (default: detected)")
	flags.StringVar(&opts.config.Sender, "from", "", "a mailbox to use as the sender (default: none needed)")
	flags.BoolVar(&opts.config.Fast, "fast", false, "check syntax and DNS only; works without port 25")
	flags.StringVar(&opts.server, "server", "", "check through your own server, as user@host, using your SSH key")
	flags.BoolVar(&opts.retry, "retry", false, "wait and check busy mail servers again; results appear at the end")
	flags.IntVar(&opts.config.PerProvider, "per-provider", 1, "connections allowed to one mail provider")
	flags.IntVar(&opts.workers, "workers", verify.DefaultWorkers, "addresses checked at the same time")
	flags.StringVar(&opts.format, "format", "text", "output format: text, json or csv")
	flags.StringVar(&opts.inputPath, "file", "", "read one address per line from a file, or - for standard input")
	flags.BoolVar(&opts.showVersion, "version", false, "print the version")
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "Usage: inboxtruth [options] address...")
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
	if opts.server != "" && !opts.config.Fast {
		server, err := tunnel.Open(ctx, opts.server)
		if err != nil {
			return err
		}
		defer server.Close()
		opts.config.Dialer = server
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
	err = checkAll(ctx, verifier, addresses, opts, func(result verify.Result) error {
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

func checkAll(ctx context.Context, verifier *verify.Verifier, addresses []string, opts options, emit func(verify.Result) error) error {
	if !opts.retry {
		return verifier.CheckAll(ctx, addresses, opts.workers, emit)
	}
	results, err := checkTwice(ctx, verifier, addresses, opts.workers)
	for _, result := range results {
		if err := emit(result); err != nil {
			return err
		}
	}
	return err
}

// checkTwice gives busy servers a second chance. The desktop app tries more often, but a script
// should not have to wait that long. If the user stops it, the results so far are returned.
func checkTwice(ctx context.Context, verifier *verify.Verifier, addresses []string, workers int) ([]verify.Result, error) {
	var results []verify.Result
	var busy []string
	err := verifier.CheckAll(ctx, addresses, workers, func(result verify.Result) error {
		if result.IsBusy() {
			busy = append(busy, result.Email)
		}
		results = append(results, result)
		return nil
	})
	if err != nil || len(busy) == 0 {
		return results, err
	}
	delay := verify.RetryDelays[0]
	fmt.Fprintf(os.Stderr, "note: some mail servers are busy (addresses: %d); checking again in %v\n", len(busy), delay)
	if err := verify.Wait(ctx, delay); err != nil {
		return results, err
	}
	newer := map[string]verify.Result{}
	err = verifier.CheckAll(ctx, busy, workers, func(result verify.Result) error {
		newer[result.Email] = result
		return nil
	})
	return settle(results, newer), err
}

// settle replaces busy results that have a newer answer. The rest keep their place, because a
// second pass that was stopped has answers for only some addresses.
func settle(results []verify.Result, newer map[string]verify.Result) []verify.Result {
	settled := slices.Clone(results)
	for i, result := range settled {
		if answer, isKnown := newer[result.Email]; isKnown && result.IsBusy() {
			settled[i] = answer
		}
	}
	return settled
}

// completeConfig detects whatever the user did not set, and says when only quick checks can work.
func completeConfig(ctx context.Context, config verify.Config) verify.Config {
	if config.Fast || config.Helo != "" {
		return config
	}
	completed := verify.DetectNetwork(ctx, config.Dialer).Complete(config)
	if completed.Fast {
		place := "this network blocks"
		if config.Dialer != nil {
			place = "your server cannot reach"
		}
		fmt.Fprintf(os.Stderr, "note: %s mail servers (port 25), so mailboxes were not checked\n", place)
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
