# Security

## Reporting a harmful card or a key leak

Please report it privately through [GitHub security advisories](https://github.com/HolyArrs/HolyArrs/security/advisories/new) on the main HolyArrs repo, not in a public issue.

Tell us the site id and what the card does wrong. If you think the signing key has leaked, say so in the title.

## What's covered

- The signed site list: `indexers.json` on the `published` branch.
- The site cards in `indexers/`.
- The workflows that check, sign and publish them.

## What happens next

We fix or remove a confirmed harmful card and publish a new list. HolyArrs picks it up at its next daily check.

If the signing key leaks, a new key ships in the next HolyArrs release.
