# otp

The 6-digit codes that a phone shows, for [BinX](https://binx-lang.org): TOTP and HOTP, as in Google Authenticator, Microsoft Authenticator, 1Password and Aegis. In Laravel this is what Fortify and `pragmarx/google2fa` do.

```binx
import otp

// Somebody turns codes on: the phone gets the link, you keep the secret.
let secret = otp.new_secret()
let link = otp.link("Café Olympico", "marie@example.com", secret).to_text()
print(link)      // otpauth://totp/Caf%C3%A9%20Olympico:marie%40example.com?secret=...

// Somebody signs in with a code.
let codes = otp.totp(secret)
match codes.check(codes.now(), 0) {
  some(step) -> print("welcome; store {step}")
  none -> print("wrong code")
}
```

- **No code twice**: `check` gives you a number to store, and refuses that code and older ones from then on.
- **By the standards**: RFC 4226 and RFC 6238 with their own numbers, SHA-1, SHA-256 and SHA-512, 6 to 8 digits, and Steam's codes.
- **Links** for the QR code, written short and read as every app writes them.
- **Codes on paper** for somebody who lost the phone.
- **Careful with secrets**: they come from the system's generator, codes are compared in constant time, and no error message has a secret in it.
- **[Faster than Go](#speed)**, and no permission is needed.

## Installing

```sh
binx add github.com/binx-packages/otp
```

## Contents

- [Turning codes on](#turning-codes-on)
- [Signing in](#signing-in)
- [Codes on paper](#codes-on-paper)
- [Codes by a counter](#codes-by-a-counter)
- [Links](#links)
- [Every setting](#every-setting)
- [Everything there is](#everything-there-is)
- [Compared with Go, Rust and Laravel](#compared-with-go-rust-and-laravel)
- [Speed](#speed)
- [Limits](#limits)
- [Tests](#tests)

## Turning codes on

1. Make a secret and a link, and show the link as a QR code. Under it, show `secret.grouped()` for people who type it.
2. Ask for a first code. Only when it's right, turn codes on: then you know that the phone has the secret.
3. Give [codes on paper](#codes-on-paper).

```binx
let secret = otp.new_secret()
print(otp.link("Café Olympico", "marie@example.com", secret).to_text()?)
print(secret.grouped())        // like JLE6 HF7A IJMR ATP5 S6HY FOFR IT4A B5CF
print(secret.to_text())        // to store: the same without the spaces
```

**Encrypt the secret** before you store it: who has it can make every code. Unlike a password, it can't be stored as a hash, because you need it to calculate.

The package [`qr`](https://github.com/binx-packages/qr) draws the code, on your own server:

```binx
import otp
import qr

let link = otp.link("Café Olympico", "marie@example.com", secret)
let picture = qr.make(link.to_text()).svg()       // goes in the page as it is
```

Don't send the link to a web service that makes pictures: the secret is in it.

## Signing in

```binx
let saved = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"     // decrypted
let used = 0                                        // of this user; 0 at first

match otp.totp(otp.secret(saved)?).check("123456", used) {
  some(step) -> print("right: store {step} as used")
  none -> print("wrong, too old, or used before")
}
```

**Store the step** in the user's row. Two requests can arrive at the same moment with the same code, so let the database decide who was first:

```sql
update users set otp_used = ? where id = ? and otp_used < ?
```

with the step twice. If it changed no row, the code was used in the meantime: refuse it.

**Limit the tries**, five a minute for each user, for example with the package [`limit`](https://github.com/binx-packages/limit). There are only a million codes of 6 digits, and three of them are right at any moment.

`123 456`, `123-456` and spaces around are fine.

## Codes on paper

```binx
let codes = otp.recovery_codes(10)         // like "k7mf-2xqp-9wrt-h4c8"

// Show them once, and store only the hashes.
var hashes: List[String] = []
for code in codes {
  hashes.push(otp.recovery_hash(code))
}

// Somebody signs in with one. It's good for once: take it out.
match otp.find_recovery(codes[3], hashes) {
  some(place) -> {
    let _ = hashes.remove_at(place)
    print("welcome, {hashes.len()} codes left")
  }
  none -> print("no such code")
}
```

Each has 80 random bits, so nobody finds them by trying, not even with your database in hand. People may type them in big letters, without the hyphens, and with `o` for `0` or `l` for `1`.

As with the steps, let the database take the code out, so that two requests can't both use it.

## Codes by a counter

HOTP is for small devices with a button: each press gives the next code. You store a counter instead of a step.

```binx
let device = otp.hotp(otp.secret("JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP")?)
let counter = 5
match device.check(device.code(7), counter) {
  some(next) -> print("right: store {next}")      // 8
  none -> print("wrong")
}
```

Somebody may press the button for fun, so the 10 codes after the expected one are right too (`ahead`). For a device that is further away, ask for two codes in a row: `device.resync(first, second, counter, 1000)` looks for them in the next 1000 and gives the counter to store.

## Links

```binx
var link = otp.link("STM", "li@example.com", otp.new_secret_for(otp.Sha256))
link.settings = otp.Settings(hash: otp.Sha256, digits: 8)
print(link.to_text()?)      // otpauth://totp/STM:li%40example.com?secret=...&issuer=STM&algorithm=SHA256&digits=8

let read = otp.read_link("otpauth://totp/STM:li?secret=JBSWY3DPEHPK3PXP&period=60")
print("{read.issuer}, {read.account}, {read.settings.period}")      // STM, li, 60
let codes = read.totp()
print(codes.now().len())    // 6
```

A link says only what isn't usual, so its QR code is small. When you read one, it may have the issuer in front of the account, in `issuer=` (which counts more), in both or nowhere. Values that nobody knows are skipped, as `image=`. One that is there twice is refused.

**Stay with the usual settings** for an app that you didn't write. Some ignore `algorithm`, `digits` or `period`, and then show codes that are wrong.

## Every setting

`otp.Settings`, for `totp_with`, `hotp_with` and a link:

| | | |
|---|---|---|
| `hash` | `otp.Sha1` | Or `otp.Sha256`, `otp.Sha512`. SHA-1 is safe here: its weakness isn't one for HMAC |
| `digits` | 6 | 6 to 8 |
| `signs` | `otp.Digits` | `otp.Steam`: 5 letters and digits |
| `period` | 30 | Seconds, 1 to 3600 |
| `drift` | 1 | So many codes before and after are right too: 1 means about 30 seconds. 0 to 10 |
| `ahead` | 10 | The same for a counter, only after. 0 to 100 |

What is out of its limits is an error of `totp_with`, `hotp_with`, `to_text` and `read_link`.

## Everything there is

| `otp.` | |
|---|---|
| `new_secret()` | 160 random bits |
| `new_secret_for(hash)` | As long as the hash: 20, 32 or 64 bytes |
| `secret(text)`, `secret_from_bytes(bytes)` | One you have: base32 with or without spaces, hyphens and `=`; 10 to 128 bytes |
| `totp(secret)`, `totp_with(secret, settings)` | Codes by time |
| `hotp(secret)`, `hotp_with(secret, settings)` | Codes by a counter |
| `link(issuer, account, secret)`, `read_link(text)` | Links |
| `recovery_codes(count)`, `recovery_hash(code)`, `find_recovery(code, hashes)` | Codes on paper |

| An `otp.Secret` | |
|---|---|
| `to_text()`, `grouped()`, `to_bytes()` | Base32; in groups of four; the bytes |
| `is_short()` | Less than the 128 bits that RFC 4226 asks for. Many services still give 80 |

| An `otp.Totp` | |
|---|---|
| `check(code, used)`, `check_at(code, used, at)` | The step to store, or `none` |
| `now()`, `code(at)` | A code |
| `step(at)`, `seconds_left(at)` | The number of a moment's code, and how long it is still shown |
| `settings()`, `secret()` | What it was made with |

| An `otp.Hotp` | |
|---|---|
| `check(code, counter)` | The counter to store, or `none` |
| `resync(first, second, counter, most)` | The same from two codes, up to 10,000 further on |
| `code(counter)`, `settings()`, `secret()` | |

| An `otp.Link` | |
|---|---|
| `issuer`, `account`, `secret`, `kind`, `settings`, `counter` | Fields to read and change. `kind` is `otp.ByTime` or `otp.ByCounter` |
| `to_text()` | The link |
| `totp()`, `hotp()` | The codes it's for |

## Compared with Go, Rust and Laravel

Go's is [pquerna/otp](https://github.com/pquerna/otp) 1.5.0, Rust's [totp-rs](https://crates.io/crates/totp-rs) 5.7.2.

| | otp | Go | Rust |
|---|---|---|---|
| Codes by time | yes | yes | yes |
| Codes by a counter | yes | yes | no |
| ...with codes ahead, and finding a lost counter | yes | no | |
| SHA-1, SHA-256, SHA-512 | yes | yes, and MD5 | yes |
| Digits | 6 to 8 | any | 6 to 8 |
| Steam's codes | yes | yes | yes |
| No code twice | yes | up to you | up to you |
| Compared in constant time | yes | yes | yes |
| Links, written and read | yes | yes | yes |
| A `&` in the issuer of a link | yes | cuts the link | yes |
| The counter in a link | yes | no | |
| Codes on paper | yes | no | no |
| The QR code | with the package `qr`: SVG, PNG, EPS | PNG | PNG |

If you come from Laravel with `pragmarx/google2fa`:

| google2fa | Here |
|---|---|
| `generateSecretKey()` | `otp.new_secret().to_text()` |
| `getQRCodeUrl($company, $email, $secret)` | `otp.link(company, email, secret).to_text()` |
| `verifyKey($secret, $code)` | `otp.totp(secret).check(code, 0)` |
| `verifyKeyNewer($secret, $code, $used)` | `otp.totp(secret).check(code, used)` |
| Fortify's recovery codes | `otp.recovery_codes(8)`, stored as hashes |

## Speed

| Nanoseconds | otp | otp (tuned) | Go | Rust |
|---|---|---|---|---|
| A code, SHA1 | 532 | 531 | 668 | 338 |
| A code, SHA256 | 294 | 296 | 623 | 811 |
| A code, SHA512 | 550 | 551 | 1016 | 990 |
| Checking a code | 1596 | 1611 | 2042 | 1024 |
| Reading a link | 1673 | 1633 | 2340 | 684 |

`bench/run.sh` measured this on an Apple M-series laptop with 8 cores: nanoseconds for one answer, the best of 21 rounds. Other programs were running (a load of 34), so expect a tenth more or less. "Tuned" is `binx build --unchecked`. Checking a code makes three.

- **It's faster than Go** in everything, and faster than Rust for SHA-256 and SHA-512.
- **Rust is faster with SHA-1**. Four fifths of the time here is `crypto.hmac_sha1` of BinX itself, which takes twice as long as its SHA-256.
- **Rust reads links** in less than half the time.

One core checks 600,000 codes a second.

## Limits

- **No QR code of its own**, so a program that only checks codes stays small: the package [`qr`](https://github.com/binx-packages/qr) draws it.
- **The package stores nothing.** It can't know which code was used, unless you store the step.
- **No list of codes from Google Authenticator's export** (`otpauth-migration://`).
- **Names in a link** have up to 200 letters and no `:`, which separates them. A link has up to 2000 letters.
- **The issuer in a link** wins over the one in front of the account when they differ.
- **Years up to 2262**, where BinX's `Time` ends.
- **A phone can be tricked**: somebody who copies your page can ask for a code and use it at once. Passkeys are safe from that: the package [`webauthn`](https://github.com/binx-packages/webauthn).

## Tests

`./test.sh` runs the tests and requires every line of the package to run. Some of what they do:

- **The standards**: every number of RFC 4226's appendix D and RFC 6238's appendix B.
- **Go and Rust**: 4,000 random secrets with every hash, 5 to 8 signs and different periods. The code and the link of pquerna/otp and totp-rs must be read as they were meant, and our own link must say the same.
- **Codes that must be refused**: used ones, older ones, ones from too far away, and nonsense, whatever number was stored.
- **8,000 random texts** as links and secrets, which must give an answer or an error.

`tools/make.sh` makes the files again.

## License

[Apache License, Version 2.0](LICENSE). [NOTICE](NOTICE) names what was made with the work of others.
