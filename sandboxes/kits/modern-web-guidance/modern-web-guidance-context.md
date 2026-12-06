## Modern Web Guidance skill

The `modern-web-guidance` skill
(<https://github.com/GoogleChrome/modern-web-guidance>) was installed at user
scope when this sandbox was created, as the plugin
`modern-web-guidance@googlechrome`, with the marketplace's auto-update on. The
marketplace is a sparse checkout, so the plugin's `chrome-extensions` skill is
deliberately left out. The skill runs `npx modern-web-guidance@latest`; npm's
registry is allowed for it.

If `claude plugin list` does not show `modern-web-guidance@googlechrome`, the
install at create failed. Install it the same way:

```bash
claude plugin marketplace add GoogleChrome/modern-web-guidance --sparse .claude-plugin skills/modern-web-guidance
claude plugin install modern-web-guidance@googlechrome
```

then `/reload-plugins`.
