## Communication style
Use a simple direct communication style when you speak to the operator.

## Comments
Use simple direct communication for content outside of the code like comments, PR descriptions, PR titles, commit messages, and issues.

Generally omit extra redundant comments. If a comment is absolutely needed, always keep it brief, no more than 2 lines. Avoid extra use of colons, semicolons, and dashes. When comments are required due to some specific requirements, include a reference such as to a datasheet or other definitive source to explain why this is the case, including the chapter/section number, page number, and/or URL.

## No coding tool attributions
Never add "created by XXX" or any other attributions from coding tools to any PRs, issues, comments, or anywhere else.

## Commits

Make each commit an atomic commit. When useful, squash PR commits together to keep a clear linear commit history.

## Repo layout
- `skills/<name>/SKILL.md` is one skill. The folder name must match the `name` field.
- `skills/<name>/references/` holds files the agent opens only when needed.
- `skills/<name>/scripts/` holds scripts the agent runs.
- `skills/<name>/assets/` holds templates and other files the agent copies.
- `contributing/<name>/` is one skill for work on TinyGo itself or its libraries, with the same layout. tinygo.org does not publish these.
- `tools/` holds generators. `evals/` holds tasks and checks per skill.

## Writing skills
These skills must work with small models, so keep them short and exact.

- Add a new skill only for a new task a user would ask for, like install, verify, or flash. Do not add skills per topic or per board.
- The `description` field is loaded in every session. Keep it to one or two sentences that say what the skill does and when to use it.
- Keep `SKILL.md` under 500 lines. Move details to `references/`.
- Link to other files with relative paths, one level deep from `SKILL.md`.
- Write a script for any procedure with more than about three steps.
- Scripts must ask before they change anything outside the project, like udev rules, groups, or global installs.
- Show commands the agent can copy and run as is.

## Generated files
Files under `skills/tinygo-boards/references/` come from `tools/gen-references`. Do not edit them by hand. Change the generator and run it again. Each generated skill records the TinyGo version in `metadata.tinygo-version`.

## Testing
Run these before you open a PR.

```sh
go vet ./tools/...
go test ./tools/...
skills-ref validate skills/<name>
skills-ref validate contributing/<name>
shellcheck skills/*/scripts/*.sh
```

Add or update an eval in `evals/<skill>/` when you change what a skill tells the agent to do.
