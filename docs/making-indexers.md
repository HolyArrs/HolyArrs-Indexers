# Making a card

You need [Go](https://go.dev/dl/) 1.27 or newer and a site you can search yourself. Plan on about fifteen minutes for an open site with a JSON API. Does it need an account? Read [Sites with an account](#sites-with-an-account) first.

- What each field, slot and reader does: [how indexers work](how-indexers-work.md).
- Working with a coding assistant? Give it [for-ai-assistants.md](for-ai-assistants.md).

No Go? Write the card (steps 1 and 2), then send it from [holyarrs.com/add-ons/indexers/submit](https://holyarrs.com/add-ons/indexers/submit/). The page checks the card in your browser, makes its test from the answer you saved, and opens the pull request for you.

Run every command from the top of the repo. Replace `<id>` with your site's id: lowercase letters, numbers and dashes, such as `nyaa`.

## 1. Look at the site's answer

Find how the site is searched: an API page, an RSS link, or the address your browser shows after a search. Open it and look at what comes back.

| You see | Reader |
|---|---|
| JSON | `json` |
| `<rss>` or `<feed>` | `rss` |
| A web page | `html`. Use your browser's **Inspect** on one result row |

Does the site have a Torznab or Newznab API, or run UNIT3D? Then it needs no reader. Write a short card as in [sites read by type](how-indexers-work.md#sites-read-by-type), try the site in HolyArrs itself, and run the last two commands under [You have an account](#you-have-an-account). `cardtry` can't search with such a card.

## 2. Write the card

Make the folder `indexers/<id>/` and copy [docs/template/card.json](template/card.json) into it. Fill in `id`, `name`, `about`, `languages`, `kinds`, `addresses` and `maintainers` (your GitHub name). Leave `private` and `sign_in` as they are, and keep `pacing` unless the site's rules ask for a longer wait. Then:

- **`search.path`**: what comes after the host in the search address, with `{text}` where the words go.
- **`categories`**: the template's `1` and `2` are examples. Put the site's own ids there, or delete `categories` and `&cat={category}`.
- **`latest`**: the request for the site's newest list, if it has one. It is how HolyArrs finds new releases without searching, so add it when you can.
- **`reader.items`**: where the list of results sits. `rss` doesn't use it.
- **`reader.fields`**: where each value sits in one result. `title` and one of `link` or `hash` are required. Add size, seeders and the others when the site gives them.

Good cards to read first: [Nyaa](../indexers/nyaa/card.json) for `rss`, and [TorrentsCSV](../indexers/torrentscsv/card.json) for a short `json` one.

## 3. Try it

```sh
go run -C .github/scripts ./cardtry -q "big buck bunny" indexers/<id>
```

It prints the request, how long the site took and the first five results. Change the card until the titles, sizes and seeders look right. Search for something the site has: an anime site won't know Big Buck Bunny.

| Add | To |
|---|---|
| `-kind tv` | Search as a show. `movie`, `tv` or `music`; the card's first kind when left out |
| `-imdb tt0111161` | Fill `{imdb}` |
| `-latest` | Read the card's newest list instead of searching |
| `-save` | Keep the answer as the card's test |

## 4. Save the test

```sh
go run -C .github/scripts ./cardtry -q "big buck bunny" -save indexers/<id>
go run -C .github/scripts ./cardcheck
```

`-save` writes three things: the site's answer (`sample.json`, `.xml` or `.html`), what the reader found in it (`expected.json`), and your site's row in the README. Open the sample and make sure nothing personal is in it.

`cardcheck` then reads every saved answer again, offline, and compares. It should end with `0 with problems`.

## 5. Open the pull request

One site per pull request. Commit the folder and `README.md`; the template has a short checklist. Once we merge it, your site shows up in HolyArrs 1.4.16 or newer (1.4.21 for a format `2` card) within a day, unless it needs a change in HolyArrs first. Later fixes to how it is searched or read reach people within a day too.

## When something is wrong

| It says | Do this |
|---|---|
| `the folder is "x" but the card's id is "y"` | Give both the same name |
| `not a card: json: unknown field` | Fix the key's spelling, or remove it |
| `the site answered with something that is not its result list` | Open the printed address in a browser. Check `reader.type` and `reader.items` |
| `the site says: ...` | That is the site's own reason, read with `error_from`. Do what it says, such as making a new key |
| `0 results` | Search for something the site has, then check `reader.items` and the `title` path |
| `the site list in README.md does not match the cards` | Run `go run -C .github/scripts ./cardcheck -list` |
| `uses was "x" and is now "y"`, or the same for `sign_in.type` | Put it back, or make a new card with a new id |
| `result 1 differs` | If the new result is right, run `go run -C .github/scripts ./cardcheck -write indexers/<id>` |

## When the site changes

Run `cardtry` again, fix the fields and save a fresh answer with `-save`. The pull request shows the old and new `expected.json` side by side.

## Sites with an account

[Ask for the site](https://github.com/HolyArrs/HolyArrs-Indexers/issues/new?template=request-a-site.yml) first, so we can agree on the site before you write its card. If its rules forbid programs like HolyArrs, it gets no card. If you can't find a rule, say so in the pull request.

HolyArrs signs in with your browser cookie (`sign_in` type `cookie`, HolyArrs 1.4.1 and newer), a key the site gives you (type `key` in a format `2` card, HolyArrs 1.4.21 and newer), or your user name and password (type `password` in a format `2` card, HolyArrs 1.4.21 and newer, see [sites with a password](how-indexers-work.md#sites-with-a-password)). Your password stays in your own HolyArrs: never put it in a card, a sample or a message to us. If your browser passed a bot check, HolyArrs also needs that browser's user agent, in **Browser user agent**.

### You have an account

You can send a normal card, made from a real answer:

1. Write the card with `"private": true`, `"sign_in": {"type": "cookie"}` and the header `"Cookie": "{cookie}"` in `search` and `latest`, as in [TorrentDay's](../indexers/torrentday/card.json). `{cookie}` stays as it is: your own cookie never goes in the card. Add `signed_out_if` and `blocked_if`, so people read why it stopped.
2. To try it, put your cookie in the `HOLYARRS_CARD_SECRET` environment variable and run `cardtry` without `-save`. It can't send your browser's user agent, so a bot check may stop it. If that happens, tell us in your request, and leave your user agent out of the card.
3. Save one page of results by hand as `sample.html` (or `.json`, `.xml`). Take out your user name, ids, passkeys and keys inside links. Keep two or three rows and change their titles.
4. Make the test and the README row, then check:

```sh
go run -C .github/scripts ./cardcheck -write indexers/<id>
go run -C .github/scripts ./cardcheck -list
go run -C .github/scripts ./cardcheck
```

### Nobody here can open it

We may still add it as **experimental**. We decide that and write the card ourselves, so please send a request and not a card.

- The card is built from what is known about how the site answers, never from a guess.
- Its sample is a page we wrote by hand, with made-up titles. The pull request says so, and `about` starts with "Experimental."
- It is checked with the three commands above. That shows the card reads our page, not that it can search the site.

#### How a site stops being experimental

We take the word off, but only a member of the site can test it. If that's you, [tell us](https://community.holyarrs.com/c/help/6), or answer in the site's request if it's still open for replies:

1. Your HolyArrs version.
2. Whether a search finds the right things. Try each kind the site has here: a movie, a show, an album.
3. Whether the newest list fills.
4. Whether a download starts.

If something fails, tell us what you searched for and what you saw. We fix the card and ask you to try again.

When all of it works, we take "Experimental." off the card. A real page of results, cleaned as in step 3 above, is welcome too, but not needed. Never send a cookie, password or passkey.
