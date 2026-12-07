# CLAUDE.md

herencia is a Go CLI that encrypts a secret with age, splits only the age key into Shamir shares, prints each share as a PDF for a trusted person, and opens the secret again from K shares. The layout follows the `go-projects` skill: `cmd/herencia`, `internal/cmd` (urfave/cli v3: `split`, `combine`, `verify`), `internal/domain` (pure: `envelope`, `shares`, `codes`, `bundle`), `internal/infra` (`pdf`, `files`).

## Commands

```bash
just ci      # lint, test -race, tidy check, build: what CI runs
just test
just lint
```

## Rules

- **Do not write Shamir arithmetic.** `shares` calls OpenBao's `sdk/v2/helper/shamir` (MPL-2.0, the code Vault has used since 2015). Do not switch to `github.com/hashicorp/vault/shamir`: it lives in the BUSL-licensed main Vault module.
- **Split only the key.** The secret is encrypted with age to a fresh hybrid (ML-KEM-768 + X25519) identity, and only its 32-octet seed is split, so a share stays one small QR code. `envelope` builds the `AGE-SECRET-KEY-PQ-1` text with its own bech32 encoder, because age keeps bech32 internal; `age.ParseHybridIdentity` checks it. Do not fall back to X25519-only recipients: the `.age` file may be stored in public places for years.
- **The code formats are versioned** (`HERENCIA:1:S:...` for shares, `HERENCIA:1:C:...` for the encrypted secret). Printed papers live for years: change a format only with a new version number, and keep reading the old one.
- **Every share carries its checks**: the set ID (mixed sets), the key check (a changed share), the CRC-24 (a typing mistake). Keep all three, and keep `combine` refusing a key that fails the key check.
- **`bundle.Make` proves the shares open the secret** before anything is written; keep that check.
- **Nothing secret goes to standard output unasked.** `verify` prints no secret and writes no file; `combine` writes the secret only where `--out` says. Files are created new (`O_EXCL`) with mode 0600.
- **Copied code names its origin.** The CRC-24 (`shares/crc24.go`), the code chunking (`codes`) and the PDF look and QR drawing (`infra/pdf`) come from respaldo; fix a bug in both repositories.
- **No secret in a public repository.** Never commit a share, a PDF, an `.age` file, a key, a real `.gpg-id`, an email address, or output from a real store; `.gitignore` refuses `*.pdf`, `*.age`, `*.txt`, `*.gpg`, `*.asc`, `*.key`. Tests split their own throwaway secrets in temporary folders.
