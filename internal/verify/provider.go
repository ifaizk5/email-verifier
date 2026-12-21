package verify

// Mail server owners whose name differs from what users call them.
var providerNames = map[string]string{
	"google.com":          "Google",
	"googlemail.com":      "Google",
	"outlook.com":         "Microsoft",
	"mx.microsoft":        "Microsoft",
	"yahoodns.net":        "Yahoo",
	"icloud.com":          "Apple",
	"protonmail.ch":       "Proton",
	"zoho.com":            "Zoho",
	"zoho.eu":             "Zoho",
	"zoho.in":             "Zoho",
	"messagingengine.com": "Fastmail",
	"yandex.net":          "Yandex",
	"yandex.ru":           "Yandex",
	"mail.ru":             "Mail.ru",
	"gmx.net":             "GMX",
	"secureserver.net":    "GoDaddy",
	"pphosted.com":        "Proofpoint",
	"mimecast.com":        "Mimecast",
}

func providerName(host string) string {
	owner := providerOf(host)
	if name, isKnown := providerNames[owner]; isKnown {
		return name
	}
	return owner
}
