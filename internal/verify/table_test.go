package verify

import (
	"errors"
	"strings"
	"testing"
)

// describe writes a table as "header / cells=>keys / ...".
func describe(table Table) string {
	parts := []string{strings.Join(table.Header, "|")}
	for _, row := range table.Rows {
		parts = append(parts, strings.Join(row.Cells, "|")+"=>"+strings.Join(row.Keys, "|"))
	}
	return strings.Join(parts, " / ")
}

func TestReadTable(t *testing.T) {
	cases := map[string]struct{ text, want string }{
		"comma":                  {"Name,Email\nAnn,ANN@Example.com\nBob,\n", "Name|Email / Ann|ANN@Example.com=>ann@example.com / Bob|=>"},
		"semicolon":              {"Name;Email\nLee, Ann;a@example.com", "Name|Email / Lee, Ann|a@example.com=>a@example.com"},
		"quoted comma":           {"Name,Email\n\"Lee, Ann\",a@example.com", "Name|Email / Lee, Ann|a@example.com=>a@example.com"},
		"no header":              {"Ann,a@example.com", "column_1|column_2 / Ann|a@example.com=>a@example.com"},
		"uneven rows":            {"Name,Email\nAnn,a@example.com,late", "Name|Email| / Ann|a@example.com|late=>a@example.com"},
		"two in one row":         {"Name,Work,Home\nAnn,a@example.com,b@example.com", "Name|Work|Home / Ann|a@example.com|b@example.com=>a@example.com|b@example.com"},
		"two in one cell":        {"Name,Email\nAnn,\"a@example.com, b@example.com\"", "Name|Email / Ann|a@example.com, b@example.com=>a@example.com|b@example.com"},
		"no address, says email": {"Name,Email,Source\nAnn,a@example.com,Web\nBob,,Email", "Name|Email|Source / Ann|a@example.com|Web=>a@example.com / Bob||Email=>"},
		"same columns twice":     {"Name,Email\nAnn,a@example.com\nName,Email\nBob,b@example.com", "Name|Email / Ann|a@example.com=>a@example.com / Bob|b@example.com=>b@example.com"},
	}
	for name, test := range cases {
		table, err := ReadTable(test.text)
		if got := describe(table); err != nil || got != test.want {
			t.Errorf("%s: got %q, %v, want %q", name, got, err, test.want)
		}
	}
}

func TestReadTableRefusesWhatItCannotMatch(t *testing.T) {
	for _, text := range []string{"", "a@example.com\nb@example.com", "a@example.com, b@example.com; Ann <c@example.com>"} {
		if _, err := ReadTable(text); !errors.Is(err, ErrPlainList) {
			t.Errorf("%q: got %v", text, err)
		}
	}
	for name, text := range map[string]string{
		"different columns": "Name,Email\nAnn,a@example.com\nEmail,Phone\nb@example.com,123",
		// ReadUnique reports the second line of such a note as a mistyped address.
		"note over lines": "Email,Note\na@example.com,\"one,\ntwo\"",
		"stray quote":     "Name,Email\n\"Ann,a@example.com\nBob,b@example.com\nplain.example.com\n",
	} {
		if table, err := ReadTable(text); !errors.Is(err, ErrUnclearTable) {
			t.Errorf("%s: got %q, %v", name, describe(table), err)
		}
	}
}
