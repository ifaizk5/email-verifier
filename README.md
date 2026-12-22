<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="brand/banner-dark.svg">
    <img src="brand/banner-light.svg" alt="InboxTruth: check addresses without sending an email" width="100%">
  </picture>
</h1>

<p align="center">
  <b>A free, open-source email verifier.</b> Find out which addresses can receive mail, without sending one.
</p>

<p align="center">
  <a href="https://github.com/ifaizk5/inboxtruth/releases/latest"><img src="https://img.shields.io/github/v/release/ifaizk5/inboxtruth?label=download&color=1b5fc1" alt="Latest release"></a>
  <a href="https://github.com/ifaizk5/inboxtruth/actions/workflows/build.yml"><img src="https://github.com/ifaizk5/inboxtruth/actions/workflows/build.yml/badge.svg?branch=main" alt="Build status"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-1b5fc1" alt="MIT license"></a>
</p>

InboxTruth asks the mail server itself whether a mailbox exists. When there is no reliable answer, it
says `unknown` and tells you why, instead of guessing.

<table>
<tr>
<td width="33%" valign="top"><img src="brand/icons/no-email.svg" width="36" height="36" alt=""><br><b>No email sent</b><br>A check asks the mail server and stops before any message.</td>
<td width="33%" valign="top"><img src="brand/icons/explained.svg" width="36" height="36" alt=""><br><b>Results explained</b><br>Every result comes with a plain reason.</td>
<td width="33%" valign="top"><img src="brand/icons/private.svg" width="36" height="36" alt=""><br><b>Private</b><br>Your lists are not uploaded to an outside checking service.</td>
</tr>
<tr>
<td width="33%" valign="top"><img src="brand/icons/bulk.svg" width="36" height="36" alt=""><br><b>Whole lists</b><br>Paste addresses, or open a CSV or TXT file.</td>
<td width="33%" valign="top"><img src="brand/icons/quick.svg" width="36" height="36" alt=""><br><b>No setup</b><br>It tests your network and picks the right kind of check.</td>
<td width="33%" valign="top"><img src="brand/icons/export.svg" width="36" height="36" alt=""><br><b>Easy export</b><br>Save results as CSV or JSON, or as TXT in the desktop app.</td>
</tr>
</table>

There are two programs, built on the same engine:

- <img src="brand/icons/terminal.svg" width="20" height="20" alt=""> **Command-line tool:** Windows, Linux and macOS
- <img src="brand/icons/desktop.svg" width="20" height="20" alt=""> **Desktop app:** Windows 10 and 11

Download either one from the [latest release](https://github.com/ifaizk5/inboxtruth/releases/latest). Neither needs an
installer. The files are not code-signed, so Windows or macOS may show a warning the first time you open them.
`SHA256SUMS` lists the checksum of each file.

## Use it

**Desktop app:** paste addresses or drop in a CSV or TXT file, then click **Check Emails**. Filter,
copy or export the results, or recheck the unknown ones. Point at any result or `?` to see what it
means. Checks are saved in History on your computer, with the list you gave and any names or other
columns in it. You can delete one, several or all of them, or turn this off in Settings. Its files are in `%AppData%\InboxTruth`. If you used it as Email Verifier, your history
and settings move there the first time you open InboxTruth.

**Big lists:** progress is saved as it goes. If the app or computer stops, open InboxTruth again and
press **Continue** to check only what is left. The progress bar estimates the time left from the
mail providers in your list. A CSV export keeps every row and column of a list that had other
columns, and adds the results in columns that start with `result_`. Lists whose rows
cannot be matched safely, for example when a note runs over several lines, export only the results,
and the app says so. **Continue** needs History, and a check made with v0.8.0 or later.

**Command line:**

Rename the downloaded file to `inboxtruth` (`inboxtruth.exe` on Windows), then run it:

```sh
inboxtruth person@example.com
inboxtruth -file contacts.csv -format csv > results.csv
```

No setup is needed. Lists can be plain text, CSV or names copied from an email program. Formats
are `text`, `json` and `csv`. Run `inboxtruth -help` for every option.

## Quick and full checks

- A **full check** asks the domain's mail server whether the mailbox exists. It needs outbound
  port 25, which many home networks and cloud hosts block.
- A **quick check** tests only the spelling and the domain. It is used automatically when port 25
  is blocked, or when you choose it with `-fast`.

To set itself up, the program greets a Google or Microsoft mail server, which reports your public
IP address back. During a full check, the mail servers you contact can also see that address.

## Fewer unknown results

Many mail servers refuse home connections, whatever the address. To get answers from them, check
through a server you rent:

1. Rent a small Linux server from a host that allows outbound port 25. Many block it, so ask first.
2. Point a name you own, such as `verify.example.com`, to the server. Set its reverse DNS to the
   same name.
3. Set up an SSH key for it, then connect once with `ssh user@verify.example.com` and accept it.
4. Enter `user@verify.example.com` under **Settings > Your own server**, or use the command line:

```sh
inboxtruth -server user@verify.example.com -retry -file contacts.csv -format csv > results.csv
```

Nothing has to be installed on the server, and its name and IP address are detected for you. If the
server cannot be used, the check stops instead of using your own connection. Domain lookups still
happen on your computer. If your key has a passphrase, unlock it first with `ssh-add`.

Some mail servers ask strangers to come back in a few minutes. The desktop app checks those
addresses again after 6 minutes, then 15 minutes, then an hour, and you can end the wait at any
time. On the command line, add `-retry` for one more try after 6 minutes.

### Confirm by email

The desktop app can settle a few important `unknown` addresses from a home connection by sending a
real email. Normal checks never do this. It happens only when you press **Confirm by email** and
approve the message.

1. Create a separate Gmail account for this and turn on 2-Step Verification.
2. Create an [app password](https://myaccount.google.com/apppasswords) for it.
3. Enter both under **Settings > Confirm by email**. The password is saved encrypted on your computer.

The app first emails a made-up address at the same domain. Only if that message bounces does it
email the real person. A bounce means the mailbox does not exist, and no bounce means it very likely
does. If the made-up address does not bounce, the result stays `unknown` and nobody is emailed. To
find bounces, the app reads new messages from mail servers in that inbox and changes nothing in it.

The limit is 20 addresses in 24 hours, because many bounces can get a mailbox suspended. Only email
people you have a lawful reason to contact.

Some results stay `unknown`, because not every mail server gives a clear answer.

## Results

| Status | Meaning |
| --- | --- |
| <img src="brand/icons/valid.svg" width="16" height="16" alt=""> `valid` | The mail server accepts this address and rejects a random one, or an email confirmed it |
| <img src="brand/icons/invalid.svg" width="16" height="16" alt=""> `invalid` | There is clear evidence that the address cannot receive mail |
| <img src="brand/icons/risky.svg" width="16" height="16" alt=""> `risky` | The domain accepts every address, or the mailbox is full or disposable |
| <img src="brand/icons/unknown.svg" width="16" height="16" alt=""> `unknown` | There was no reliable answer; the reason says why |

No tool can be certain without sending an email. Some servers accept an address and
bounce the message later.

Only check addresses you have a lawful reason to process. High volumes can get your IP
address blocked.

## Build

Requires Go 1.27.5 or later, and Node.js 22 or later for the desktop app. The script needs Bash; on
Windows, use Git Bash and a folder with a short path, because npm creates long file names.

```sh
go test ./...
./build.sh v0.7.0
```

GitHub Actions runs the same tests and build for every change. To publish a release, give its version
a section in `CHANGELOG.md`, then push a tag such as `v0.7.0`.

- `internal/verify`: the engine both programs use, with the shared explanations
- `internal/tunnel`: checks through your own server, over SSH
- `internal/confirm`: the optional confirmation by email, with a fake Gmail for its tests
- `internal/secret`: the saved app password, encrypted by Windows
- `internal/report`: CSV, TXT and JSON output
- `internal/history`: saved checks
- `brand`: the logo, icons and colors, with a [short guide](brand/README.md)
- `cmd/inboxtruth`: the command-line tool
- `cmd/inboxtruth-gui`: the desktop app, built with Wails, React and TypeScript
- `cmd/accuracy`: compares saved results with a list of addresses whose real state you know. Run
  `go run ./cmd/accuracy labels.csv results.csv`

## License

[MIT](LICENSE)
