# herencia

![El Pasaporte logo: a passport with a key on its cover](https://raw.githubusercontent.com/elpasaporte/.github/main/brand/logo.svg)

*Herencia* is Spanish for "inheritance": herencia gives the people you trust emergency access to your [gopass](https://github.com/gopasspw/gopass) password store. It splits a secret, such as the passphrase of the store's key or a [respaldo](https://github.com/elpasaporte/respaldo) recovery kit, into N shares with Shamir's secret sharing, prints each share as its own PDF with a QR code, and opens the secret again from any K of them.

It is part of [elpasaporte](https://github.com/elpasaporte), a family of tools that bring a gopass store to every device.

## Warning

**Never photograph a share, and never scan it into a phone gallery, a cloud drive, a mailbox or a chat.** Phones copy photos and scans to the cloud without asking, and K copies in one cloud account are the secret. Print each share, give the paper to its holder, and delete the PDFs. When you open the secret, scan with a QR reader that keeps the text on the device, and delete the scanned text afterwards.

## How it works

1. herencia encrypts the secret with [age](https://age-encryption.org) to a new random key. The recipient is age's post-quantum hybrid (ML-KEM-768 with X25519), because the encrypted file may be kept for years where anyone can copy it.
2. It splits only that key, 32 octets, into N shares of which any K open it. So every share is small, one QR code, whatever the size of the secret.
3. It writes the encrypted secret to `<name>.age`. When it is 4 KiB or less (a passphrase and some notes), every share's paper also prints it as QR codes, so K papers alone are enough.
4. Before it writes anything, it reads every share back from its text and opens the secret with it.

The Shamir arithmetic is [OpenBao's `helper/shamir`](https://github.com/openbao/openbao/tree/main/sdk/helper/shamir), the code HashiCorp Vault has split its root key with since 2015, in open review and production use for a decade. HashiCorp's own copy now lives in the main `hashicorp/vault` module under the Business Source License; OpenBao keeps it under the MPL-2.0 in a small module. herencia does not write its own field arithmetic.

## What to split

Your heirs need two things to read the store: the GPG key and its passphrase. A respaldo kit holds the key, protected by the passphrase. Two ways work:

- **Split the passphrase.** Write the passphrase, and where the respaldo kit and the store's git repository are, into a small text file and split it. It fits on the papers, so K shares are all your heirs need besides the kit. This is the usual choice.
- **Split the kit itself.** Split the kit PDF. It is too large for the papers, so keep copies of `<kit>.pdf.age` where your heirs will find it: a USB stick, a cloud drive, an email to yourself. It is safe there, because it opens only with K shares. Split the passphrase too, or the kit opens to a key nobody can use.

## Choosing K and N

K is how many people must agree to open the secret. N − K is how many shares can be lost, destroyed or refused while the secret still opens.

- **K is at least 2.** With K = 1 every share is the secret.
- **No one household should hold K shares.** People who live together can meet without anyone else knowing, and one fire can destroy all their papers.
- **N − K is at least 1, better 2.** Papers get lost, and people move away or die.
- **K should not be so small that K people are easy to gather against your will,** nor so large that K people cannot be found in an emergency.

2 of 3 suits a small circle (a partner and two relatives); 3 of 5 suits a wider one. A notary or a lawyer can keep one share with written instructions for when to release it. Give one person two shares only when you mean their word to count twice.

## Who keeps what

- **Each holder** keeps one paper share, offline, somewhere safe, like a passport.
- **The `.age` file** (when the secret is too large for the papers) goes where your heirs will find it. Copies are safe anywhere.
- **You** keep a list of who holds which share number and the set ID, not the shares.

A new split makes a new set with a new key: its shares do not mix with the old ones. It does not revoke the old papers, though: if K old holders could still meet, change the secret itself (the passphrase) as well.

## What a holder can and cannot do alone

A share alone, or any K − 1 shares together, give away nothing about the secret: every possible key fits them equally well. They do not open the `.age` file.

A holder can read from their paper what it is: the set ID, the share number, K and N. They can check that it still reads with `herencia verify`. The paper also carries a 64-bit check of the key (a SHA-256 of it), which finds a wrong combination; it gives nothing away of a 256-bit random key.

With K − 1 others, a holder can open the secret. Choose holders you trust with that, and agree with each one when to use it.

## Install

```bash
go install github.com/elpasaporte/herencia/cmd/herencia@latest
```

herencia needs nothing else. A recovered key also works with the `age` tool itself.

## Split

```bash
herencia split --in passphrase.txt --threshold 3 --shares 5 \
  --holder "First person" --holder "Second person" --holder "Third person" \
  --holder "Fourth person" --holder "Fifth person" \
  --note "The respaldo kit is in the safe at home."
```

This writes `passphrase.txt.age` and `passphrase-share-1-of-5.pdf` to `passphrase-share-5-of-5.pdf`. `--out-dir` chooses the folder and `--name` the name; `--holder` and `--note` are optional and printed on the papers. `--text` also writes each share as a text file, for a holder who keeps it on an encrypted device. herencia never writes over a file, and every file it writes is readable by you only.

Each paper has a cover page that says what the paper is, what its holder can do with it and how to open the secret; a page with the share as a QR code and as text to type; and, when the secret fits, the encrypted secret as C codes.

## Check

```bash
herencia verify --in scanned.txt
```

verify reads scanned or typed shares and says which share each is and whether it reads correctly. With K shares or more it also checks that they combine to the key they were made from, and, with `--encrypted` or the C codes, that the secret opens. It prints nothing secret and writes nothing.

## Open the secret

Scan the share code of K papers into one text file, one code per line, in any order, and the C codes of any one paper when they are there. If a code does not scan, type the text under it: spaces, line breaks and upper or lower case do not matter. Then:

```bash
herencia combine --in scanned.txt --out passphrase.txt
herencia combine --in scanned.txt --encrypted kit.pdf.age --out kit.pdf   # a secret too large for the papers
```

`--in` can be given once per file. With `--identity`, combine writes the age key instead of the secret, so `age -d -i key.txt passphrase.txt.age` opens it.

## Why a wrong share is found

Each check finds one kind of mistake:

- **A typing or scanning mistake:** every share ends in a CRC-24 of its text, and herencia names the code that does not match.
- **Shares of different sets:** every share carries the set ID; shares of two splits are refused, even of the same secret.
- **A changed share:** a share changed with a correct checksum combines to a wrong key, which the key check finds. Given more than K shares, combine and verify find the combination that matches and name the share that does not fit.
- **A changed `.age` file:** age authenticates every part of it.

## The format

A share is one line of upper-case text, which a QR code holds in alphanumeric mode:

```text
HERENCIA:1:S:<set id>:K<threshold>:<index>/<total>:<key check>:<share>:<CRC-24>
```

The encrypted secret, when it is printed, is cut into codes of 256 octets:

```text
HERENCIA:1:C:<set id>:<index>/<total>:<CRC-24 of the whole file>:<base16 chunk>
```

Papers live for years, so the `1` is a version: a new format gets a new number, and herencia keeps reading the old one.

## Develop

```bash
just ci    # golangci-lint, tests with the race detector, go mod tidy, build
```

The tests split throwaway secrets in temporary folders. They combine every subset of K shares and more of several splits, and check that fewer than K shares, mixed sets, a changed share and a changed `.age` file are refused. They also scan every QR code back: with gozxing always, and with `zbarimg` when it is installed.

## License

[MIT](LICENSE)
