# Planning a split

This page helps you choose what to split, how many shares to make and who keeps them. The [README](../README.md) has the commands, and [design.md](design.md) has how herencia works inside.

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
