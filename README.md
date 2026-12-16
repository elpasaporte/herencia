# herencia

![El Pasaporte logo: a passport with a key on its cover](https://raw.githubusercontent.com/elpasaporte/.github/main/brand/logo.svg)

*Herencia* is Spanish for "inheritance": herencia gives the people you trust emergency access to your [gopass](https://github.com/gopasspw/gopass) password store. It splits a secret, such as the passphrase of the store's key or a [respaldo](https://github.com/elpasaporte/respaldo) recovery kit, into N shares with Shamir's secret sharing, prints each share as its own PDF with a QR code, and opens the secret again from any K of them.

It is part of [elpasaporte](https://github.com/elpasaporte), a family of tools that bring a gopass store to every device.

## Warning

**Never photograph a share, and never scan it into a phone gallery, a cloud drive, a mailbox or a chat.** Phones copy photos and scans to the cloud without asking, and K copies in one cloud account are the secret. Print each share, give the paper to its holder, and delete the PDFs. When you open the secret, scan with a QR reader that keeps the text on the device, and delete the scanned text afterwards.

## Status

herencia has no release yet. Install it from source.

## Install

```bash
go install github.com/elpasaporte/herencia/cmd/herencia@latest
```

herencia needs nothing else. A recovered key also works with the `age` tool itself.

## Use

Before you split, read [docs/planning.md](docs/planning.md): what to split, how to choose K and N, and who keeps what.

Split a secret into 5 shares, of which any 3 open it:

```bash
herencia split --in passphrase.txt --threshold 3 --shares 5 \
  --holder "First person" --holder "Second person" --holder "Third person" \
  --holder "Fourth person" --holder "Fifth person" \
  --note "The respaldo kit is in the safe at home."
```

This writes `passphrase.txt.age` and `passphrase-share-1-of-5.pdf` to `passphrase-share-5-of-5.pdf`. `--out-dir` chooses the folder and `--name` the name. `--holder` and `--note` are optional and printed on the papers. `--text` also writes each share as a text file, for a holder who keeps it on an encrypted device. herencia never writes over a file, and only you can read the files it writes.

Check scanned or typed shares. `verify` says which share each is and whether it reads correctly. With K shares or more, it also checks that they combine to their key, and, with `--encrypted` or the C codes, that the secret opens. It prints nothing secret and writes nothing:

```bash
herencia verify --in scanned.txt
```

To open the secret, scan the share code of K papers into one text file, one code per line, in any order. Add the C codes of any one paper when they are there. If a code does not scan, type the text under it: spaces, line breaks and case do not matter.

```bash
herencia combine --in scanned.txt --out passphrase.txt
herencia combine --in scanned.txt --encrypted kit.pdf.age --out kit.pdf   # a secret too large for the papers
```

`--in` can be given once per file. With `--identity`, combine writes the age key instead of the secret, so `age -d -i key.txt passphrase.txt.age` opens it.

herencia encrypts the secret with age and splits only the age key. [docs/design.md](docs/design.md) has how it works, how it finds a wrong share, and the code format.

## Develop

```bash
just ci    # golangci-lint, tests with the race detector, go mod tidy, build
```

## License

[MIT](LICENSE)
