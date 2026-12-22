# Making a card

You need [Go](https://go.dev/dl/) 1.27 or newer and a site that anyone can search without signing in. Plan on about fifteen minutes for a site with a JSON API.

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

One site per pull request. Commit the folder and `README.md`; the template has a short checklist. Once we merge it, your site comes to HolyArrs with a release. Later fixes to how it is searched or read reach people within a day.

## When something is wrong

| It says | Do this |
|---|---|
| `the folder is "x" but the card's id is "y"` | Give both the same name |
| `not a card: json: unknown field` | Fix the key's spelling, or remove it |
| `the site answered with something that is not its result list` | Open the printed address in a browser. Check `reader.type` and `reader.items` |
| `0 results` | Search for something the site has, then check `reader.items` and the `title` path |
| `the site list in README.md does not match the cards` | Run `go run -C .github/scripts ./cardcheck -list` |
| `result 1 differs` | If the new result is right, run `go run -C .github/scripts ./cardcheck -write indexers/<id>` |

## When the site changes

Run `cardtry` again, fix the fields and save a fresh answer with `-save`. The pull request shows the old and new `expected.json` side by side.

## Sites with an account

HolyArrs 1.4.1 and newer can sign in to a card's site with the person's browser cookie (`sign_in` type `cookie`); it has no field for a card's API key yet. A new site also needs a HolyArrs release that lists it, so [ask for the site](https://github.com/HolyArrs/HolyArrs-Indexers/issues/new?template=request-a-site.yml) first.
