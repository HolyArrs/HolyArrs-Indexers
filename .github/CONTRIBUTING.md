# Adding or fixing a site

A pull request adds or fixes one site, in its own folder `indexers/<id>/`. The guide is [docs/making-indexers.md](../docs/making-indexers.md). You need Go 1.27 or newer and nothing else.

Before you open it, run these from the top of the repo:

```sh
go run -C .github/scripts ./cardtry -q "big buck bunny" -save indexers/<id>
go run -C .github/scripts ./cardcheck
```

The first asks the real site and saves its answer as the card's test. The second checks every card, offline. The same check runs on your pull request.

What we look for:

- The card is written fresh for this repo, not copied or converted from another project's site files.
- The saved answer has nothing personal in it: no user name, passkey or cookie.
- `gap_ms` is 2000 or more, unless the site's own rules say otherwise.
- The site allows searching by programs like HolyArrs. If its rules forbid it, it gets no card. If you can't find a rule, say so in the pull request, and let `about` tell people to check first.

A site with an account? [Ask for it](https://github.com/HolyArrs/HolyArrs-Indexers/issues/new?template=request-a-site.yml) first, then follow [Sites with an account](../docs/making-indexers.md#sites-with-an-account). Only we add experimental cards, for sites nobody here can open. Please don't send a card with a made-up answer.

A site that changed is fixed the same way: correct the card, save a fresh answer, open a pull request.

Changes to anything else, such as the tools or the page, are welcome too. Open them as their own pull request.
