package verify

// Explanation describes a reason in plain words. Detail says what it means for the user.
type Explanation struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

// Statuses explains each status.
var Statuses = map[Status]string{
	Valid:   "The mail server accepts this address. It should be safe to use.",
	Invalid: "This address cannot receive mail. Remove it from your list.",
	Risky:   "Mail may arrive, but the mailbox cannot be confirmed or has a problem. Use it with care.",
	Unknown: "There was no reliable answer. This does not mean the address is bad.",
}

// Reasons explains each reason code.
var Reasons = map[string]Explanation{
	"mailbox_accepted": {
		"Mailbox accepted",
		"The mail server accepted this address and rejected a made-up one, so the mailbox very likely exists.",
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
		"The mail server was too slow or closed the connection. Try again later.",
	},
	ReasonConnectionFailed: {
		"Could not connect",
		"The mail server could not be reached. It may be down, or this network may block port 25.",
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
