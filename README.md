# Email Verifier

Checks whether an email address can receive mail, without sending an email.

There are two programs, built on the same engine:

- **Command-line tool:** Windows, Linux and macOS
- **Desktop app:** Windows 10 and 11

Download either one from the Releases page. Neither needs an installer. The files are not
code-signed, so Windows or macOS may show a warning the first time you open them.
`SHA256SUMS` lists the checksum of each file.

## Use it

**Desktop app:** paste addresses or drop in a CSV or TXT file, then click **Check Emails**. Filter,
copy or export the results, or recheck the unknown ones. Point at any result or `?` to see what it
means. Finished checks are saved in History on your computer. You can delete them, or turn this off
in Settings. Its files are in `%AppData%\EmailVerifier`.

**Command line:**

```sh
email-verifier person@example.com
email-verifier -file contacts.csv -format csv > results.csv
```

No setup is needed. Lists can be plain text, CSV or names copied from an email program. Formats
are `text`, `json` and `csv`. Run `email-verifier -help` for every option.

## Quick and full checks

- A **full check** asks the domain's mail server whether the mailbox exists. It needs outbound
  port 25, which many home networks and cloud hosts block.
- A **quick check** tests only the spelling and the domain. It is used automatically when port 25
  is blocked, or when you choose it with `-fast`.

To set itself up, the program greets a Google or Microsoft mail server, which reports your public
IP address back. During a full check, the mail servers you contact can also see that address.

Many mail servers refuse home connections, and those results are `unknown`. For the best results,
run the program on a server with its own domain and matching reverse DNS, and set a mailbox you own:

```sh
email-verifier -helo verify.example.com -from check@example.com person@example.org
```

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

Requires Go 1.27.5 or later, and Node.js 22 or later for the desktop app. The script needs Bash; on
Windows, use Git Bash and a folder with a short path, because npm creates long file names.

```sh
go test ./...
./build.sh v0.3.0
```

- `internal/verify`: the engine both programs use, with the shared explanations
- `internal/report`: CSV, TXT and JSON output
- `internal/history`: saved checks
- `cmd/email-verifier`: the command-line tool
- `cmd/email-verifier-gui`: the desktop app, built with Wails, React and TypeScript

## License

[MIT](LICENSE)
