package report

import (
	"strings"
	"testing"

	"github.com/ifaizk5/email-verifier/internal/verify"
)

func render(t *testing.T, format string, result verify.Result) string {
	t.Helper()
	var output strings.Builder
	write, err := New(format, &output)
	if err != nil {
		t.Fatal(err)
	}
	if err := write(result); err != nil {
		t.Fatal(err)
	}
	return output.String()
}

func TestCSVEscapesFormulas(t *testing.T) {
	got := render(t, "csv", verify.Result{Email: "=cmd()@example.com", Status: verify.Valid})
	if !strings.Contains(got, "\n'=cmd()@example.com,valid,") {
		t.Errorf("formula was not escaped: %s", got)
	}
}

func TestTextHidesTerminalCodes(t *testing.T) {
	if got := render(t, "text", verify.Result{Email: "\x1b[31mred"}); strings.Contains(got, "\x1b") {
		t.Errorf("terminal code was printed: %q", got)
	}
}

func TestJSONIsOneLine(t *testing.T) {
	got := render(t, "json", verify.Result{Email: "a@example.com", Reply: "550 one\ntwo"})
	if strings.Count(got, "\n") != 1 || !strings.Contains(got, `"email":"a@example.com"`) {
		t.Errorf("got %q", got)
	}
}

func TestUnknownFormat(t *testing.T) {
	if _, err := New("xml", &strings.Builder{}); err == nil {
		t.Error("expected an error")
	}
}
