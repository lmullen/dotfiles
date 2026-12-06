## Chrome modern-web-guidance plugin

Google Chrome's `modern-web-guidance` Claude Code plugin
(<https://github.com/GoogleChrome/modern-web-guidance>) was installed at user
scope when this sandbox was created, from the `googlechrome` marketplace, with
the marketplace's auto-update on. Use its guidance for web platform work
(HTML, CSS, browser APIs, performance, accessibility).

If `claude plugin list` does not show `modern-web-guidance@googlechrome`, the
install at create failed; install it with
`claude plugin marketplace add GoogleChrome/modern-web-guidance` and
`claude plugin install modern-web-guidance@googlechrome`, then
`/reload-plugins`.
