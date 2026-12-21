package verify

import (
	"errors"
	"strings"

	"golang.org/x/net/idna"
)

const (
	maxAddressLength = 254
	maxLocalLength   = 64
	localSymbols     = "!#$%&'*+-/=?^_`{|}~."
)

var (
	errBadSyntax = errors.New("invalid address syntax")
	// Valid under the email standards, but not something this checker can test.
	errUnsupported = errors.New("unsupported address form")
)

var domainProfile = idna.New(
	idna.MapForLookup(),
	idna.BidiRule(),
	idna.StrictDomainName(true),
	idna.VerifyDNSLength(true),
)

// Address is a checked address whose parts are safe to place in an SMTP command.
type Address struct {
	Local  string
	Domain string
}

func (a Address) String() string { return a.Local + "@" + a.Domain }

// ParseAddress trims the input and lowercases the domain. The local part is kept as written.
func ParseAddress(input string) (Address, error) {
	input = strings.TrimSpace(input)
	at := strings.LastIndexByte(input, '@')
	if at < 1 || at == len(input)-1 || hasControl(input) {
		return Address{}, errBadSyntax
	}
	local, rawDomain := input[:at], input[at+1:]
	if isUnsupported(local, rawDomain) {
		return Address{}, errUnsupported
	}
	domain, err := NormalizeDomain(rawDomain)
	if err != nil {
		return Address{}, err
	}
	address := Address{Local: local, Domain: domain}
	if !isDotAtom(local) || len(address.String()) > maxAddressLength {
		return Address{}, errBadSyntax
	}
	return address, nil
}

// NormalizeDomain returns the lowercase ASCII form of a fully qualified domain.
func NormalizeDomain(input string) (string, error) {
	domain, err := domainProfile.ToASCII(input)
	if err != nil || !strings.Contains(domain, ".") {
		return "", errBadSyntax
	}
	return domain, nil
}

func isUnsupported(local, domain string) bool {
	isQuoted := len(local) > 1 && local[0] == '"' && local[len(local)-1] == '"'
	isIPLiteral := domain[0] == '[' && domain[len(domain)-1] == ']'
	return isQuoted || isIPLiteral || !isASCII(local)
}

func isDotAtom(local string) bool {
	if len(local) > maxLocalLength || strings.Contains(local, "..") {
		return false
	}
	if local[0] == '.' || local[len(local)-1] == '.' {
		return false
	}
	return strings.IndexFunc(local, func(r rune) bool { return !isLocalRune(r) }) < 0
}

func isLocalRune(r rune) bool {
	isLetter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
	return isLetter || r >= '0' && r <= '9' || strings.ContainsRune(localSymbols, r)
}

func hasControl(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return r < ' ' || r == 0x7f }) >= 0
}

func isASCII(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return r > 0x7f }) < 0
}
