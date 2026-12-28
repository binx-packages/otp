# Contributing to otp

Thanks for helping! otp is BinX's package for the 6-digit codes of a phone.

## Reporting a problem or an idea

Questions and open-ended ideas go to the [discussions board](https://github.com/orgs/binx-lang/discussions), shared by every BinX repository. For a bug or a concrete change, use the issue forms: they ask for what's needed to act on it (a secret you made up, the settings, the moment, the code you expected, `binx --version`). Never send a secret that somebody uses. Search the issues first; it may already be there. A security problem (a wrong code that is taken, a code that is taken twice, a secret in a message) goes to GitHub's private [Report a vulnerability](https://github.com/binx-packages/otp/security/advisories/new) form, never a public issue.

## Pull requests

Every change comes with a test, and `./test.sh` passes: it runs the tests and requires every line of the package to run. Format with `binx fmt`, and say what changed in the README.

Three rules come before all others:

- **No secret in a message.** Errors go to logs.
- **Checking takes the same time** for every code of the same length: `find` in `codes/maker.bx` never stops early.
- **No cryptography of our own.** Hashes, random bytes and comparisons are `crypto`'s.

The files of `tests/data/` are what Go and Rust answer. `tools/make.sh` makes them again. Don't edit them by hand. Random texts are new with each seed: `binx test tests/links_test.bx tests/secrets_test.bx --seed 1`, and 2, 3...

For anything bigger than a fix, open an issue first. One pull request per change.

Everything else (how to behave, what makes a good change) is in the [BinX contributing guide](https://github.com/binx-lang/compiler/blob/main/CONTRIBUTING.md).

## License of contributions

This repository is licensed under the [Apache License, Version 2.0](LICENSE). By sending a pull request, you agree that your contribution is licensed the same way (section 5 of the license), including its patent grant. Only send code you wrote yourself, or code whose license allows it.
