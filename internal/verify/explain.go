package verify

// Explanation describes a reason in plain words. Detail says what it means for the user.
type Explanation struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

// Statuses explains each status.
var Statuses = map[Status]string{
	Valid:   "The mail server gave good evidence that this address exists. It should be safe to use.",
	Invalid: "There is clear evidence that this address cannot receive mail. Remove it from your list.",
	Risky:   "The mailbox cannot be confirmed, or it has a problem. Mail may still arrive, so use it with care.",
	Unknown: "There was not enough information to decide. This does not mean the address is bad.",
}

// Reasons explains each reason code.
var Reasons = map[string]Explanation{
	"mailbox_accepted": {
		"Mailbox accepted",
		"The mail server accepted this address and rejected a made-up one, so the mailbox very likely exists.",
	},
	"confirmed_by_email": {
		"Confirmed by email",
		"Your email to a made-up address at this domain bounced, and your email to this address did not. The mailbox very likely exists.",
	},
	"email_inconclusive": {
		"Email gave no clear answer",
		"The bounces from this domain did not show whether the mailbox exists. Some domains accept every address, or never report a failure.",
	},
	"bad_syntax": {
		"Not a valid address",
		"The address is written incorrectly. Look for a missing @, a space or an extra dot.",
	},
	"domain_no_mail": {
		"Domain has no email",
		"The part after the @ does not exist or does not accept mail. Check it for a typo.",
	},
	"mailbox_not_found": {
		"Mailbox does not exist",
		"The mail server said there is no such mailbox.",
	},
	"mailbox_disabled": {
		"Mailbox is disabled",
		"The mailbox exists but has been switched off.",
	},
	"mailbox_full": {
		"Mailbox is full",
		"The mailbox exists but has no space, so mail may bounce for now.",
	},
	"catch_all": {
		"Domain accepts everything",
		"This domain accepts any address, even made-up ones, so this mailbox cannot be confirmed.",
	},
	"catch_all_unverified": {
		"Accepted, not confirmed",
		"The mail server accepted this address, but it could not be tested with a made-up one.",
	},
	"disposable": {
		"Disposable address",
		"This is a temporary email service. The mailbox may soon stop being used.",
	},
	"blocked": {
		"Mail server refused to answer",
		"The mail server refused this computer, not the address. This is common on home connections.",
	},
	"ip_blocked": {
		"Internet address blocked",
		"The mail server does not accept your IP address, which is common on home connections. Trying again will not help. Your own server can, or confirming by email in the desktop app.",
	},
	"own_server_unavailable": {
		"Your server did not respond",
		"The connection to your own server failed, so this address was not checked. Check that the server is on, then try again.",
	},
	"provider_paused": {
		"Paused for this provider",
		"This provider refused several checks in a row. Wait 15 minutes, then check again.",
	},
	"temporary_failure": {
		"Mail server is busy",
		"The mail server asked to try again later. Check this address again in about 15 minutes.",
	},
	"timeout": {
		"No answer in time",
		"The mail server did not respond in time. You can check this address again later.",
	},
	ReasonConnectionFailed: {
		"Could not connect",
		"The mail server could not be reached. A network restriction or the provider's security policy may be the cause.",
	},
	"unsafe_mail_server": {
		"No public mail server",
		"The domain points to a private network address, so the check was stopped for safety.",
	},
	"dns_failure": {
		"Domain lookup failed",
		"The domain could not be looked up. Check your internet connection, then try again.",
	},
	"unsupported_address": {
		"Address type not supported",
		"The address uses a rare format that this program cannot check.",
	},
	"smtp_not_checked": {
		"Domain is fine, mailbox not checked",
		"The domain accepts mail. A quick check does not ask whether this mailbox exists.",
	},
	"unrecognised_reply": {
		"Unclear answer",
		"The mail server refused the address without a clear reason, so it is not marked invalid.",
	},
}

// Terms explains technical words in one or two short sentences.
var Terms = map[string]string{
	"smtp":        "Simple Mail Transfer Protocol. Mail servers use it to talk to each other, and it can show whether an address would be accepted.",
	"dns":         "Domain Name System. It helps find the mail servers that receive email for a domain.",
	"mx":          "Mail Exchange record. It names the mail server that receives email for a domain.",
	"tls":         "Encryption that protects the connection between mail servers.",
	"port25":      "The network port mail servers use to talk to each other. Many home and office networks block it.",
	"fullCheck":   "Asks the mail server whether the mailbox exists. No email is sent.",
	"quickCheck":  "Checks the spelling and the domain only. It works on any network, but cannot confirm a mailbox.",
	"hostname":    "The name this computer gives to mail servers. It is detected for you. Change it only if you run a server with its own domain.",
	"sender":      "An address you own, shown to mail servers during a check. Leave it empty unless many servers refuse to answer.",
	"perProvider": "How many connections to one mail provider may be open at once. Higher is faster, but providers may block you. Keep it at 1 on a home connection.",
	"workers":     "How many addresses are checked at the same time across all providers.",
	"server":      "Mail servers often refuse home connections. A server you rent, with port 25 open, gets more answers. The app connects to it with your SSH key.",
	"confirm":     "Sends a short email from your Gmail address and watches for a bounce. Use it for a few unknown results that matter to you.",
	"appPassword": "A 16-letter password that Google creates for one app. Your Google account needs 2-Step Verification first. You can delete it at any time.",
	"provider":    "The company that runs the mail server for this address.",
}
