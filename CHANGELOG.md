# Changelog

This project follows [Semantic Versioning](https://semver.org). Before 1.0.0, a minor
version may change behaviour.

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
