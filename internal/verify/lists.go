package verify

import "strings"

func setOf(names ...string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[name] = true
	}
	return set
}

var roleNames = setOf(
	"abuse", "admin", "billing", "contact", "help", "hostmaster", "info", "jobs",
	"marketing", "no-reply", "noreply", "office", "postmaster", "sales",
	"security", "support", "webmaster",
)

var disposableDomains = setOf(
	"10minutemail.com", "dispostable.com", "fakeinbox.com", "getnada.com",
	"guerrillamail.com", "guerrillamail.net", "maildrop.cc", "mailinator.com",
	"mailnesia.com", "mintemail.com", "mohmal.com", "sharklasers.com",
	"temp-mail.org", "tempmail.com", "throwawaymail.com", "trashmail.com",
	"yopmail.com",
)

// Exact matches only: close-spelling guesses would flag real providers such as mail.com.
var domainTypos = map[string]string{
	"gamil.com": "gmail.com", "gmai.com": "gmail.com", "gmail.con": "gmail.com",
	"gmaill.com": "gmail.com", "gmial.com": "gmail.com", "gnail.com": "gmail.com",
	"hotmai.com": "hotmail.com", "hotmail.con": "hotmail.com", "hotmial.com": "hotmail.com",
	"hotnail.com": "hotmail.com", "iclod.com": "icloud.com", "icloud.con": "icloud.com",
	"outlok.com": "outlook.com", "outlook.con": "outlook.com", "outloook.com": "outlook.com",
	"yaho.com": "yahoo.com", "yahoo.con": "yahoo.com", "yahooo.com": "yahoo.com",
}

func isRole(local string) bool {
	name, _, _ := strings.Cut(strings.ToLower(local), "+")
	return roleNames[name]
}

func suggestionFor(address Address) string {
	domain, isTypo := domainTypos[address.Domain]
	if !isTypo {
		return ""
	}
	return Address{Local: address.Local, Domain: domain}.String()
}
