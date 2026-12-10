## Claude Code configuration

This sandbox's user settings (`~/.claude/settings.json`, `~/.claude.json`)
were set when it was created:

- **Status line:** /usr/local/bin/claude-statusline, registered under
  `statusLine`. Two lines. The first shows the sandbox name, the model and
  its effort level, and the project and git branch of the checkout being
  edited (a linked worktree shows as `<project>/<branch>`). The second shows
  how full the context window is, a cold prompt cache with the tokens the
  next message will process again, and the 5-hour usage once it reaches 70%.
  The permission mode is left to Claude Code's footer. A project's own
  `.claude/settings.json` can override it with a `statusLine` of its own.
- **Remote Control** starts with every session (`remoteControlAtStartup`).
- **Theme** is `light`.
