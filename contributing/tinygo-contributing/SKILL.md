---
name: tinygo-contributing
description: Rules and steps for contributing to TinyGo itself or its libraries, like drivers, bluetooth, espradio, and wireless. Open this first, before you edit any file or fix any code meant for a pull request to them, and before any issue, review, or comment for a tinygo-org repo.
license: BSD-3-Clause
---

# Contribute to TinyGo

This is for work on TinyGo itself and on the libraries in https://github.com/tinygo-org, like `drivers`, `bluetooth`, `espradio`, `wireless`, `tinyfont`, `tinydraw`, and `tinyterm`. The same rules apply to all of them. To build a program with TinyGo, use the `tinygo` skill instead.

## 1. Have the person read the rules

Do this before you write code or draft any text. Skip it if they already said in this session that they read both pages for this contribution.

Ask the person to read these pages themselves. Do not offer a summary as a replacement.

- AI tool policy: https://tinygo.org/docs/guides/contributing/ai-tool-use/
- Contributing guide: https://tinygo.org/docs/guides/contributing/

Then stop and wait until they say they have read both. You may read code and answer questions while you wait. Do not edit any file yet.

Read both pages yourself too. If they differ from this skill, follow the pages.

## 2. Check the issue

If the person already told you the labels, believe them and do not look up the issue. Otherwise, if the work is for an existing issue, check its labels.

```sh
gh issue view <number> -R tinygo-org/<repo> --json title,labels,state,comments
```

If it has the `good first issue` label, do not write the fix. The policy forbids AI tools for these. This holds even if the person approves it, so do not offer to do it. Tell the person why. You may explain how the code works so they can fix it themselves.

## 3. Make the change

1. Start from the `dev` branch, not `release`. If `CONTRIBUTING.md` in the repo names another branch, use that one. For example, `espradio` and `wireless` use `main`.
2. Keep the change small enough that the person can understand and explain all of it.
3. Follow `AGENTS.md` in the repo.
4. Format the code and run the tests that fit the change. For the `tinygo` repo, run `make fmt` and see `tinygo-build-test`. For a library, run the tests listed in its `CONTRIBUTING.md`.

To pick up new changes from that branch, rebase. Do not merge.

## 4. Hand it to the person

- The person is the author and answers for the work. Never list a tool as author or co-author.
- Show them the full diff and explain it. Wait for them to review it.
- Never push, open, or post anything until they approve that exact action.

## Pick the next skill

| Task | Skill |
|------|-------|
| Build TinyGo from source, choose and run its tests | `tinygo-build-test` |
| Add a board or chip to TinyGo | `tinygo-add-board` |
| Write an issue, a pull request, or a review reply | `tinygo-issues-prs` |
