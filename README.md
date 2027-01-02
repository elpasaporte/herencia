# herencia

<p align="center">
  <img src=".github/assets/banner.webp" alt="herencia: a panda gives puzzle pieces of a glowing key to a fox, a rabbit and a hedgehog" width="880">
</p>

<p align="center">
  <a href="https://github.com/elpasaporte/herencia/actions/workflows/ci.yaml"><img src="https://img.shields.io/github/actions/workflow/status/elpasaporte/herencia/ci.yaml?branch=main&style=flat-square&label=ci" alt="ci"></a>
  <a href="https://github.com/elpasaporte/herencia/blob/main/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/elpasaporte/herencia?style=flat-square&color=0891b2" alt="go"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-6366f1?style=flat-square" alt="license"></a>
  <a href="https://elpasaporte.github.io"><img src="https://img.shields.io/badge/part_of-El_Pasaporte-312e81?style=flat-square" alt="El Pasaporte"></a>
</p>

*Herencia* is Spanish for "inheritance". herencia gives the people you trust emergency access to your passwords: it splits one secret into pieces, and only enough pieces together open it again.

- 🧩 **You choose the numbers**: for example 5 people, and any 3 of them together.
- 🔒 **One piece alone is useless**, so no single person can open your secret.
- 📄 **On paper**: each person gets a PDF with a QR code and instructions.
- ✅ **Checked**: a wrong, mixed or mistyped piece is found.

It is part of [El Pasaporte](https://github.com/elpasaporte), a family of tools around one [gopass](https://www.gopass.pw/) password store. The secret can be the passphrase of the store's key, or a [respaldo](https://github.com/elpasaporte/respaldo) recovery kit.

```mermaid
flowchart LR
  S[your secret] --> H[herencia split]
  H --> A[share 1] & B[share 2] & C[share 3] & D[share 4] & E[share 5]
  A & C & E --> J[herencia combine]
  J --> O[your secret again]
  classDef s fill:#0891b2,stroke:#164e63,color:#fff
  classDef h fill:#6366f1,stroke:#312e81,color:#fff
  classDef p fill:#fecdd3,stroke:#be123c,color:#1c1917
  class S,O s
  class H,J h
  class A,B,C,D,E p
```

> [!CAUTION]
> **Never photograph a share, and never scan it into a phone gallery, a cloud drive, a mailbox or a chat.** Phones copy photos and scans to the cloud without asking, and K copies in one cloud account are the secret. Print each share, give the paper to its holder, and delete the PDFs. When you open the secret, scan with a QR reader that keeps the text on the device, and delete the scanned text afterwards.

## 📦 Install

```bash
go install github.com/elpasaporte/herencia/cmd/herencia@latest
```

herencia needs nothing else. A recovered key also works with the `age` tool itself.

> [!NOTE]
> herencia has no release yet, so you install it from source.

## ✂️ Split a secret

Before you split, read [docs/planning.md](docs/planning.md): what to split, how to choose K and N, and who keeps what.

Split a secret into 5 shares, of which any 3 open it:

```bash
herencia split --in passphrase.txt --threshold 3 --shares 5 \
  --holder "First person" --holder "Second person" --holder "Third person" \
  --holder "Fourth person" --holder "Fifth person" \
  --note "The respaldo kit is in the safe at home."
```

This writes `passphrase.txt.age` and `passphrase-share-1-of-5.pdf` to `passphrase-share-5-of-5.pdf`. `--out-dir` chooses the folder and `--name` the name. `--holder` and `--note` are optional and printed on the papers. `--text` also writes each share as a text file, for a holder who keeps it on an encrypted device. herencia never writes over a file, and only you can read the files it writes.

## 🔎 Check the shares

`verify` says which share each is and whether it reads correctly. With K shares or more, it also checks that they combine to their key, and, with `--encrypted` or the C codes, that the secret opens. It prints nothing secret and writes nothing:

```bash
herencia verify --in scanned.txt
```

## 🔓 Open the secret

To open the secret, scan the share code of K papers into one text file, one code per line, in any order. Add the C codes of any one paper when they are there. If a code does not scan, type the text under it: spaces, line breaks and case do not matter.

```bash
herencia combine --in scanned.txt --out passphrase.txt
herencia combine --in scanned.txt --encrypted kit.pdf.age --out kit.pdf   # a secret too large for the papers
```

`--in` can be given once per file. With `--identity`, combine writes the age key instead of the secret, so `age -d -i key.txt passphrase.txt.age` opens it.

herencia encrypts the secret with age and splits only the age key. [docs/design.md](docs/design.md) has how it works, how it finds a wrong share, and the code format.

## 🛠️ Development

```bash
just ci    # golangci-lint, tests with the race detector, go mod tidy, build
```

## License

[MIT](LICENSE). The illustration in the banner was made with an image model.
