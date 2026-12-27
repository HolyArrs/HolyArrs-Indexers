## What this changes

<!-- One line: "Adds <site>", "Fixes <site>: <what broke>", or what else it does. -->

## For a site card

<!-- Delete this part if you didn't change a card. -->

- [ ] One site per pull request, in `indexers/<id>/`.
- [ ] `cardtry` found real results on the site, and the saved answer is a real one.
- [ ] `go run -C .github/scripts ./cardcheck` passes.
- [ ] The saved answer has nothing personal in it.
- [ ] The site allows searching by programs like HolyArrs, or I found no rule about it and `about` says to check first.
- [ ] The card waits long enough between calls.
- [ ] The card is written fresh for this repo, not copied or converted from another project's files.
- [ ] I'm listed in `maintainers` and will look after this card.

## For an experimental card

<!-- Only the HolyArrs team adds these. Delete this part for any other card. It replaces the boxes above about real results and the site's rules. -->

- [ ] Nobody here has tried it on the site. The sample is a page we made, with made-up titles.
- [ ] It is built from known facts about how the site answers. No guesses.
- [ ] We found no rule against programs like HolyArrs. `about` starts with "Experimental: not tried by us yet." and tells people to check the site's rules first.

## Made with an AI assistant?

- [ ] Yes. I ran `cardcheck` myself, and `cardtry` unless the card is experimental, and read the card through.
