# Contributing to KooperEdit

Thanks for your interest in KooperEdit! Bug reports, ideas, documentation
fixes, example scripts and code are all welcome.

By taking part you agree to follow the [Code of Conduct](CODE_OF_CONDUCT.md).

## Ways to help

- **Report a bug:** open an [issue](https://github.com/colboycolinmeeks/kooperedit/issues/new/choose).
  Include the output of `ke --version`, your terminal and operating system,
  the keyboard layout (QEdit or VS Code), and the steps that cause it.
- **Suggest a feature:** open an issue describing what you want to do and
  why. If it's a QEdit feature you remember, say how QEdit behaved.
- **Share a script:** a useful `init.js` snippet or workspace transform can
  go in the samples in [SCRIPTING.md](SCRIPTING.md) or in **Script →
  Examples**.
- **Fix something:** issues labelled `good first issue` are a good start.
  For anything bigger than a small fix, please open an issue first so we can
  agree on the approach before you spend time on it.
- **Security problems:** please **don't** open a public issue; see
  [SECURITY.md](SECURITY.md).

## Development setup

You need Go (see `go.mod`; Go downloads a newer toolchain automatically if
needed), `make`, and a terminal.

```sh
git clone https://github.com/colboycolinmeeks/kooperedit.git
cd kooperedit
make            # builds ./bin/ke
make check      # gofmt check, go vet and the tests: what CI runs
./bin/ke README.md
```

[docs/development.md](docs/development.md) explains the code layout, how the
editor fits together, how the tests work and how to add a command.

## Making a change

1. Fork the repository and create a branch from `main`.
2. Make your change, with tests. The tests drive a real editor on a simulated
   screen, so most behaviour can be tested; see
   [docs/development.md](docs/development.md#testing).
3. Keep the documentation in step:
   - user-visible behaviour: [docs/user-guide.md](docs/user-guide.md) and,
     if it matters to new users, [README.md](README.md);
   - the scripting API: [SCRIPTING.md](SCRIPTING.md) and
     [docs/scripting.md](docs/scripting.md);
   - new or rebound commands, or a dependency change: run `make docs`, which
     regenerates `docs/commands.md`, the command tables in `SCRIPTING.md`,
     `CHANGELOG.md` and `THIRD_PARTY_LICENSES.md`.
4. Run `make check`. Tests fail if generated docs are out of date, if a
   sample in `SCRIPTING.md` stops working, or if a Go file lacks the licence
   header.
5. Open a pull request and fill in the template.

### Code style

- `gofmt` formatting (`make fmt`), and `go vet` clean.
- Every Go file starts with the licence header:

  ```go
  // Copyright 2026 Colin Meeks
  // SPDX-License-Identifier: Apache-2.0
  ```

  Keep that header in files you change. You keep the copyright in your own
  contributions; there is no CLA to sign.
- Prefer small, focused pull requests. Commit messages in the style
  `feat: …`, `fix: …`, `docs: …` are appreciated but not required.
- Keep both keyboard layouts working: if you add a key, think about the
  QEdit and the VS Code layout.
- New dependencies need a good reason, and must have a licence compatible
  with Apache 2.0 (MIT, BSD, Apache 2.0 and similar).

### Release notes

If your change is something users will notice, add a line to the notes of
the next release at the top of `Releases` in
[internal/editor/version.go](internal/editor/version.go), or mention it in
the pull request and the maintainer will. Those notes become **Help → What's
new**, `CHANGELOG.md` and the GitHub release description.

## Licence

KooperEdit is licensed under the [Apache License 2.0](LICENSE). Under
section 5 of that licence, any contribution you intentionally submit for
inclusion (for example as a pull request) is licensed under the same terms,
unless you clearly state otherwise. Only submit work that you wrote or have
the right to submit under this licence.
