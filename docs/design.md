# Design

This page says how herencia protects a secret, how it finds a wrong share, and the format of its codes. The [README](../README.md) has the commands.

## How it works

1. herencia encrypts the secret with [age](https://age-encryption.org) to a new random key. The recipient is age's post-quantum hybrid (ML-KEM-768 with X25519), because the encrypted file may be kept for years where anyone can copy it.
2. It splits only that key, 32 octets, into N shares of which any K open it. So every share is small, one QR code, whatever the size of the secret.
3. It writes the encrypted secret to `<name>.age`. When it is 4 KiB or less (a passphrase and some notes), every share's paper also prints it as QR codes, so K papers alone are enough.
4. Before it writes anything, it reads every share back from its text and opens the secret with it.

The Shamir arithmetic is [OpenBao's `helper/shamir`](https://github.com/openbao/openbao/tree/main/sdk/helper/shamir), the code HashiCorp Vault has split its root key with since 2015, in open review and production use for a decade. HashiCorp's own copy now lives in the main `hashicorp/vault` module under the Business Source License; OpenBao keeps it under the MPL-2.0 in a small module. herencia does not write its own field arithmetic.

## The papers

Each paper has a cover page that says what the paper is, what its holder can do with it and how to open the secret; a page with the share as a QR code and as text to type; and, when the secret fits, the encrypted secret as C codes.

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

## Tests

The tests split throwaway secrets in temporary folders. They combine every subset of K shares and more of several splits, and check that fewer than K shares, mixed sets, a changed share and a changed `.age` file are refused. They also scan every QR code back: with gozxing always, and with `zbarimg` when it is installed.
