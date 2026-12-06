# modern-web-guidance

A [Docker Sandboxes](https://docs.docker.com/ai/sandboxes/)
[kit](https://docs.docker.com/ai/sandboxes/customize/kits/) (schemaVersion 3,
`kind: mixin`) that installs the
[Modern Web Guidance](https://github.com/GoogleChrome/modern-web-guidance)
skill for Claude Code in the sandboxes that do web development. It installs
only that skill, not the `chrome-extensions` skill the same plugin bundles.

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
(`just sandboxes` from the dotfiles root) to pick it up.

## How it works

Two `lifecycle@1` install hooks, both best-effort: a failure prints a warning
and the sandbox is still created. The agent context tells Claude how to
install the plugin by hand.

**Node and npm** (as root). The skill does its work by running
`npx modern-web-guidance@latest`, which needs Node 22 or later. If the
sandbox has no `npx`, the hook installs `nodejs-24` and `npm` from the DHI apt
repository (DHI's `nodejs-24` has no npm of its own). Where mise provides
Node, its shims come first on PATH and the apt copy goes unused.

**The plugin** (as the agent user, after Claude Code is installed):

1. `claude plugin marketplace add GoogleChrome/modern-web-guidance --sparse .claude-plugin skills/modern-web-guidance`
   clones the marketplace (named `googlechrome`) as a sparse checkout and
   declares it, with its sparse paths, under `extraKnownMarketplaces` in
   `~/.claude/settings.json`. The plugin's source is the repository itself,
   so leaving `skills/chrome-extensions` out of the checkout leaves it out of
   the plugin. The sparse paths are kept when the marketplace updates.
2. `claude plugin install modern-web-guidance@googlechrome --scope user`
   installs the plugin and enables it under `enabledPlugins`.
3. Auto-update, which the plugin's instructions turn on in `/plugin`, has no
   CLI flag. The hook sets `autoUpdate: true` with `jq` on the marketplace's
   entry in `~/.claude/settings.json` and in
   `~/.claude/plugins/known_marketplaces.json`, which are where that toggle is
   kept. Claude Code then refreshes the marketplace and updates the plugin
   when it starts.

`network-policy@1` opens apt's hosts and GitHub at install, and GitHub (for
auto-update) and `registry.npmjs.org` (for the skill's `npx`) at runtime.

## Verify inside a sandbox

```bash
claude plugin details modern-web-guidance@googlechrome   # Skills (1): modern-web-guidance
jq .extraKnownMarketplaces ~/.claude/settings.json      # sparsePaths, autoUpdate: true
jq .googlechrome.autoUpdate ~/.claude/plugins/known_marketplaces.json   # true
npx -y modern-web-guidance@latest search "light dismiss dialog"
```
