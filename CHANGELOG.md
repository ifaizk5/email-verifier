# Changelog

This project follows [Semantic Versioning](https://semver.org). Before 1.0.0, a minor
version may change behaviour.

## [Unreleased]

### Added

- The desktop app saves progress while it checks. After a crash, a power cut or **Stop**, press **Continue** to check only the addresses that are left
- A CSV export keeps the rows and columns of your own file and adds the results next to them. For such lists, the result columns now start with `result_`
- The progress bar shows an estimate of the time left
- Tick several checks in History, or all of them, and delete them together

### Changed

- One slow or busy mail provider no longer holds up the others. The number of connections to each provider stays the same
- The desktop app checks busy mail servers again up to three times, after 6 minutes, 15 minutes and an hour. **Finish now** ends the wait
- History now also keeps the list you gave, including any names or other columns in it

### Fixed

- Accented letters in files saved with Excel's plain CSV format are read correctly
- Several addresses inside one quoted cell are read correctly
- Stopping the command-line tool with Ctrl+C no longer drops answers that arrived out of order

## [0.7.0] - 2026-12-22

### Changed

- **Email Verifier is now InboxTruth.** The checks and results are the same
- The command is now `inboxtruth`, and the downloads are named `inboxtruth-cli` and `inboxtruth-gui`. Scripts that use the old names need updating
- The desktop app moves your history, settings and connected mailbox to `%AppData%\InboxTruth` the first time it opens. Close older copies first; they will no longer show that history

## [0.6.1] - 2026-12-22

### Fixed

- **Choose file** closed the desktop app before a CSV or TXT file could be picked

## [0.6.0] - 2026-12-22

### Added

- **Confirm by email** in the desktop app: settle a few `unknown` addresses by sending a real email from your own Gmail address and watching for bounces. It is off until you connect a mailbox, and sends only when you approve it
- New reasons `confirmed_by_email` and `email_inconclusive`

## [0.5.1] - 2026-12-22

### Added

- `cmd/accuracy` compares saved results with a list of addresses whose real state you know

### Fixed

- An address could be reported as `valid` when the server refused the made-up test address only because of your internet address. It is now `risky`
- Refusals that mention the sender IP or a failed reverse DNS lookup now use `ip_blocked`

### Changed

- The rules version is 4

## [0.5.0] - 2026-12-21

### Added

- Check through your own server over SSH, so mail servers that refuse home connections can answer. Use **Your own server** in Settings, or `-server user@host`
- Automatic second check after 6 minutes for mail servers that ask to try again later. It is on in the desktop app and can be turned off in Settings. On the command line, use `-retry`
- New reasons `ip_blocked` and `own_server_unavailable`. Both have the status `unknown`

### Changed

- Refusals of your internet address now use `ip_blocked` instead of `blocked`, and are no longer marked `retryable`. The rules version is 3
- The made-up address used to test a domain stays the same between checks, so a second check can succeed

## [0.4.0] - 2026-12-21

### Added

- A logo and icon, shown in the desktop app, on both Windows programs and in the README
- Name, version and copyright in the file details of both Windows programs

### Fixed

- The title bar now has the same color as the rest of the desktop app in both themes. The app draws it itself, because Windows 10 only offers white or black

### Changed

- The button that makes the menu smaller moved to the title bar

## [0.3.0] - 2026-12-21

### Added

- Redesigned desktop app with Dashboard, Email Checker, History, Settings and About pages
- Light and dark themes that follow Windows, or stay on the one you choose. The title bar matches
- Results table with search, sorting, status and provider filters, and row selection
- Recheck for addresses that came back `unknown`
- History of finished and stopped checks, stored only on your computer
- Export to CSV, TXT or JSON, using the current filters and order
- Duplicates and unreadable entries are shown before a check starts
- A `provider` field in JSON and CSV output, for example Google or Microsoft
- Settings for hostname, sender address and connection limits in the desktop app

### Changed

- The desktop app checks each address once. The command-line tool still returns every row
- Results appear in the desktop app as soon as they are ready

### Fixed

- Lists with very long lines can be read
- A name in front of an address, such as `Ann Doe ann@example.com`, no longer makes the entry invalid

### Known limits

- Addresses at one provider are checked one after another, so a long list of Gmail addresses is slow

## [0.2.0] - 2026-12-21

### Added

- Automatic setup: the programs detect whether full checks can work and which hostname to use
- Tooltips and plain-language explanations for every status, reason and setting
- Lists can be pasted from an email program or opened from a CSV file; the desktop app also accepts dropped files
- Result filters, progress and copying in the desktop app
- An `explanation` column in CSV output
- MIT license

### Changed

- `-helo` and `-from` are now optional. Without them, the command-line tool runs a full check when the network allows it, and a quick check otherwise
- Text output shows a description instead of the reason code; JSON and CSV keep the code
- Classification rules are now version 2

### Fixed

- A server that allows only one recipient per message no longer makes a catch-all address look `valid`

## [0.1.0] - 2026-12-21

First release.

### Added

- Syntax, typo, disposable-domain and role-address checks
- Mail server lookup, with support for null MX and domains without MX records
- SMTP mailbox check that never sends a message
- Catch-all detection, remembered for each domain while the program runs
- A status and reason for every result
- One connection per mail provider by default, with a pause after repeated blocks
- Command-line tool for Windows, Linux and macOS, with text, JSON and CSV output
- Desktop app for Windows, with CSV export

### Known limits

- Accuracy has not been measured on real mailboxes yet
- The disposable-domain and typo lists are small starter lists
- Temporary failures are not retried automatically
