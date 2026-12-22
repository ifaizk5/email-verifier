package fakegmail

import (
	"encoding/base64"
	"strings"
)

// isRightPassword reads "AUTH PLAIN <base64 of \0user\0password>".
func isRightPassword(line string) bool {
	fields := strings.Fields(line)
	decoded, err := base64.StdEncoding.DecodeString(fields[len(fields)-1])
	return err == nil && strings.HasSuffix(string(decoded), "\x00"+AppPassword)
}
