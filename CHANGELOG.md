# Changelog

This project follows [Semantic Versioning](https://semver.org). Before 1.0.0, a minor
version may change behaviour.

## [Unreleased]

### Added

- MIT license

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
