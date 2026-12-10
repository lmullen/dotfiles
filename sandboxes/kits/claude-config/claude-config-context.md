## Claude Code configuration

This sandbox's user settings (`~/.claude/settings.json`, `~/.claude.json`)
were set when it was created:

- **Status line:** /usr/local/bin/claude-statusline, registered under
  `statusLine`. Two lines. The first shows the sandbox name and the project
  and git branch of the checkout being edited (a linked worktree shows as
  `<project>/<branch>`). The second shows the model and its effort level,
  how full the context window is, a cold prompt cache with the tokens the
  next message will process again, and the 5-hour usage once it reaches 70%.
  The permission mode is left to Claude Code's footer. A project's own
  `.claude/settings.json` can override it with a `statusLine` of its own.
- **Footer link badges** (`footerLinksRegexes`): a GitHub issue or pull
  request URL, or an `owner/repo#123` reference, in the conversation becomes
  a clickable badge below the input box; pull requests are labelled `PR`. A
  bare `#123` does not, since it names no repository; write
  `owner/repo#123` or the full URL when a link is wanted. The patterns match
  any text in the conversation and cannot tell a real issue from an invented
  one, so in examples and test data use placeholder owners (`owner/`,
  `org/`, `user/`), which are skipped, never a real repository with a
  made-up number.
- **Remote Control** starts with every session (`remoteControlAtStartup`).
- **Theme** is `light`.
