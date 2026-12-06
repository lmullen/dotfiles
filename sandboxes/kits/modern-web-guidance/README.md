# modern-web-guidance

A [Docker Sandboxes](https://docs.docker.com/ai/sandboxes/)
[kit](https://docs.docker.com/ai/sandboxes/customize/kits/) (schemaVersion 3,
`kind: mixin`) that installs Google Chrome's
[modern-web-guidance](https://github.com/GoogleChrome/modern-web-guidance)
Claude Code plugin in the sandboxes that do web development.

```text
modern-web-guidance/
├── modern-web-guidance.yaml          # the descriptor (# syntax=docker/sandbox-kit:3)
├── modern-web-guidance-context.md    # the agent-context body
└── README.md
```

It is declaration-only: there is no dockerfile, so nothing is built.

## Use

```yaml
kits:
  - /Users/lmullen/github/lmullen/dotfiles/sandboxes/kits/modern-web-guidance
```

Kits apply when a sandbox is created, so an existing sandbox must be recreated
(`just sandboxes` from the dotfiles root) to pick it up. Until then, the same
thing can be done by hand in a running sandbox with the plugin's own
instructions:

```text
/plugin marketplace add GoogleChrome/modern-web-guidance
/plugin install modern-web-guidance@googlechrome
/plugin          # select the googlechrome marketplace, enable auto-update
/reload-plugins
```

## How it works

One `lifecycle@1` install hook, run as the agent user after Claude Code is
installed (`requires: ["claude"]`):

1. `claude plugin marketplace add GoogleChrome/modern-web-guidance` clones the
   marketplace (named `googlechrome`) and declares it under
   `extraKnownMarketplaces` in `~/.claude/settings.json`.
2. `claude plugin install modern-web-guidance@googlechrome --scope user`
   installs the plugin and enables it under `enabledPlugins`.
3. Auto-update, which the plugin's instructions turn on in `/plugin`, has no
   CLI flag. The hook sets `autoUpdate: true` with `jq` on the marketplace's
   entry in `~/.claude/settings.json` and in
   `~/.claude/plugins/known_marketplaces.json`, which are where that toggle is
   kept. Claude Code then refreshes the marketplace and updates the plugin
   when it starts.

The hook is best-effort: if the install fails (a network problem, say), it
prints a warning and the sandbox is still created. The agent context tells
Claude how to install it by hand.

`network-policy@1` opens the GitHub hosts the clone uses, at install and at
runtime (for auto-update). The lmullen-agent kit already allows them at
runtime; listing them here keeps this kit self-contained.

## Verify inside a sandbox

```bash
claude plugin list                    # modern-web-guidance@googlechrome, enabled
jq '.extraKnownMarketplaces, .enabledPlugins' ~/.claude/settings.json
jq .googlechrome.autoUpdate ~/.claude/plugins/known_marketplaces.json   # true
```
