package main

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/ifaizk5/email-verifier/internal/report"
	"github.com/ifaizk5/email-verifier/internal/verify"
)

const resultEvent = "result"

// App holds the methods the window can call.
type App struct {
	ctx context.Context

	detecting sync.Mutex
	network   *verify.Network

	mu      sync.Mutex
	cancel  context.CancelFunc
	results []verify.Result
}

// CheckRequest is what the user entered in the window.
type CheckRequest struct {
	Text   string `json:"text"`
	Fast   bool   `json:"fast"`
	Helo   string `json:"helo"`
	Sender string `json:"sender"`
}

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

// Explanations is the wording for every status and reason.
type Explanations struct {
	Statuses map[verify.Status]string      `json:"statuses"`
	Reasons  map[string]verify.Explanation `json:"reasons"`
}

// Explanations returns the wording the window shows in its tooltips.
func (a *App) Explanations() Explanations {
	return Explanations{Statuses: verify.Statuses, Reasons: verify.Reasons}
}

// Network reports what this connection allows. It detects once, then reuses the answer.
func (a *App) Network() verify.Network {
	a.detecting.Lock()
	defer a.detecting.Unlock()
	if a.network == nil {
		network := verify.DetectNetwork(a.ctx)
		a.network = &network
	}
	return *a.network
}

// ForgetNetwork makes the next call to Network detect the connection again.
func (a *App) ForgetNetwork() {
	a.detecting.Lock()
	defer a.detecting.Unlock()
	a.network = nil
}

// Count returns how many addresses the text holds.
func (a *App) Count(text string) (int, error) {
	addresses, err := verify.ReadAddresses(strings.NewReader(text))
	return len(addresses), err
}

// Check tests every address and sends each result to the window as it is ready.
// Stopping early is not an error: finished results are kept.
func (a *App) Check(request CheckRequest) error {
	addresses, err := verify.ReadAddresses(strings.NewReader(request.Text))
	if err != nil {
		return err
	}
	if len(addresses) == 0 {
		return errors.New("enter at least one address")
	}
	config := verify.Config{
		Helo: request.Helo, Sender: request.Sender, Fast: request.Fast, PerProvider: 1,
	}
	if !config.Fast {
		config = a.Network().Complete(config)
	}
	verifier, err := verify.New(config)
	if err != nil {
		return err
	}
	ctx, err := a.begin()
	if err != nil {
		return err
	}
	defer a.end()
	err = verifier.CheckAll(ctx, addresses, verify.DefaultWorkers, func(result verify.Result) error {
		a.keep(result)
		runtime.EventsEmit(a.ctx, resultEvent, result)
		return nil
	})
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

// Stop ends the current check, if there is one.
func (a *App) Stop() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
	}
}

// Export saves the latest results as CSV. It returns an empty path if the user cancels.
func (a *App) Export() (string, error) {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export results",
		DefaultFilename: "email-results.csv",
		Filters:         []runtime.FileFilter{{DisplayName: "CSV files (*.csv)", Pattern: "*.csv"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	return path, saveCSV(path, a.latest())
}

func saveCSV(path string, results []verify.Result) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	return errors.Join(writeCSV(file, results), file.Close())
}

func writeCSV(file *os.File, results []verify.Result) error {
	write, err := report.NewCSV(file)
	if err != nil {
		return err
	}
	for _, result := range results {
		if err := write(result); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) begin() (context.Context, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		return nil, errors.New("a check is already running")
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancel, a.results = cancel, nil
	return ctx, nil
}

func (a *App) end() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cancel()
	a.cancel = nil
}

func (a *App) keep(result verify.Result) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.results = append(a.results, result)
}

func (a *App) latest() []verify.Result {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]verify.Result(nil), a.results...)
}
