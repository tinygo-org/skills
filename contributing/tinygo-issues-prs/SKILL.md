---
name: tinygo-issues-prs
description: Prepare a bug report, feature request, pull request, or review reply for a tinygo-org repo. Use when the person wants to open or answer something on the TinyGo GitHub.
license: BSD-3-Clause
---

# Issues and pull requests

Use the `tinygo-contributing` skill first. The person must have read the AI tool policy and the contributing guide.

Never post anything yourself without approval. Save the draft to a file outside the repo, unless the person names a path. Let the person edit it, and post it only when they say yes to that text.

## Before you write

Search for the same problem, open and closed. `<repo>` is the repo with the problem, like `tinygo`, `drivers`, or `bluetooth`.

```sh
gh search issues --repo tinygo-org/<repo> "<words>"
gh search prs --repo tinygo-org/<repo> "<words>"
```

If one exists, show it to the person. A comment there is often better than a new issue.

## Bug report

1. Make the smallest program that shows the problem. Run it yourself.
2. Try it with standard Go if it can run there, to see if the behavior differs.
3. Try the `dev` branch if you can. It may already be fixed.

Include only this.

- What happened and what should happen
- The small program
- The exact command and its output
- The output of `tinygo version`, and the target or board
- For a library, its version from `go.mod`

Say what you know and what you guess. Do not add a cause or a fix that you did not check.

Do not open a public issue for a security problem. Ask the person to contact the maintainers privately first.

## Pull request

- The target branch is `dev`, unless `CONTRIBUTING.md` in the repo names another one.
- One change per pull request. Leave out unrelated cleanup.
- Use a title like `machine/rp2: fix the ADC clock` or `bme280: fix the pressure reading`, with the package first.
- The policy strongly recommends that the person writes the description. Offer to fix the language of their text. If they want a draft from you, keep it short.

The description says why the change is needed, how it works, how it was tested, and what is still open. Name the board if it ran on hardware.

## Review comments

The person should answer reviewers themselves. Explain the feedback and the code to them, so that they can answer. Do not paste reviewer comments into a tool and post back what it says.
