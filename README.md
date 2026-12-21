# Email Verifier

Checks whether an email address can receive mail, without sending an email.

There are two programs, built on the same engine:

- **Command-line tool:** Windows, Linux and macOS
- **Desktop app:** Windows 10 and 11

Download either one from the Releases page. Neither needs an installer. The files are not
code-signed, so Windows or macOS may show a warning the first time you open them.
`SHA256SUMS` lists the checksum of each file.

## Quick check

This tests the syntax and the domain. It needs no setup.

```sh
email-verifier -fast person@example.com
```

## Full check

This also asks the domain's mail server whether the mailbox exists.

```sh
email-verifier -helo verify.example.com -from check@example.com person@example.org
```

You need:

1. A network that allows outbound port 25. Many home networks and cloud hosts block it.
2. A hostname you control (`-helo`), with matching reverse DNS.
3. A real mailbox you control (`-from`), ideally on a separate domain with SPF.

Without matching DNS, many mail servers refuse the check and the result is `unknown`.

## Lists

```sh
email-verifier -fast -file addresses.txt -format csv > results.csv
```

The file holds one address per line. Formats are `text`, `json` and `csv`. Run
`email-verifier -help` for every option.

## Results

| Status | Meaning |
| --- | --- |
| `valid` | The mail server accepts this address and rejects a random one |
| `invalid` | There is clear evidence that the address cannot receive mail |
| `risky` | The domain accepts every address, or the mailbox is full or disposable |
| `unknown` | There was no reliable answer; the reason says why |

No tool can be certain without sending an email. Some servers accept an address and
bounce the message later.

Only check addresses you have a lawful reason to process. High volumes can get your IP
address blocked.

## Build

Requires Go 1.27.5 or later. The script needs Bash; on Windows, use Git Bash.

```sh
go test ./...
./build.sh v0.1.0
```

The code is in three parts: `internal/verify` is the engine, `internal/report` writes
results, and `cmd/` holds the two programs.

## License

[MIT](LICENSE)
