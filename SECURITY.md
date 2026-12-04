# Security policy

## Supported versions

Security fixes are made for the latest release. Please upgrade to it before
reporting a problem.

| Version | Supported |
|---|---|
| 1.0.x (latest) | Yes |
| Earlier development builds | No |

## Reporting a vulnerability

Please **do not report security problems in public issues**. Instead, report
them privately, either way:

- with GitHub's **[Report a vulnerability](https://github.com/colboycolinmeeks/kooperedit/security/advisories/new)**
  form (the repository's **Security** tab), or
- by email to [support@colinmeeks.com](mailto:support@colinmeeks.com), with
  "KooperEdit security" in the subject.

Please include:

- the version (`ke --version`) and operating system;
- what the problem is and what an attacker could do with it;
- steps or a file that reproduces it.

KooperEdit is maintained by one person in their own time, so there is no
guaranteed response time. You should hear back within a week. Once the
problem is confirmed, a fix will be released as soon as practical, and you
will be credited in the release notes unless you would rather not be.

## What counts as a vulnerability

Examples of things to report privately:

- opening or viewing a file (without running any script) causing code to
  run, files to be written, or a crash that can be triggered on purpose;
- the editor writing to files other than the ones you asked it to save;
- release downloads that don't match `SHA256SUMS`.

### By design

Scripts are trusted code. `init.js`, files in `scripts/`, scripts you run
with `ke -s`, **Script → Run** or the script workspace, and macros all run
with **your** permissions: `editor.shell()`, `editor.readFile()` and
`editor.writeFile()` can do anything you can. That a script can run commands
or change files is therefore not a vulnerability, so only run scripts you
trust. (A way for a document to make the editor run a script *without* you
asking would be one.)
