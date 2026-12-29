# Writing a HolyArrs site card: a guide for AI assistants

Give this file to your assistant along with the site's address. It holds every rule a card must follow.

---

You are writing one HolyArrs site card: a JSON file at `indexers/<id>/card.json` that tells HolyArrs how to search one site and where each value sits in its answer. It holds no code. Follow these rules exactly.

Look at the site's real answer before you write anything. If you can't open the site, ask the person to paste one answer, with anything personal taken out. If nobody can get one, stop: don't write the card. Never guess a path or a selector, and never make up an answer or a sample.

## Rules

1. Write the card fresh from the site's own answer. Never copy or convert files from Jackett, Prowlarr, Cardigann or any other project.
2. Use only the keys on this page. Unknown keys fail the check. The exact rules are in https://raw.githubusercontent.com/HolyArrs/HolyArrs-Indexers/main/docs/template/card.schema.json, and https://raw.githubusercontent.com/HolyArrs/HolyArrs-Indexers/main/indexers/nyaa/card.json is a real card.
3. `id`: up to 40 lowercase letters, numbers and dashes, with no dash first or last, the same as the folder name. `name`: up to 60 characters. `about`: up to 160. The whole card: up to 32 KB.
4. `addresses`: `https://` only, no `/` at the end. HolyArrs uses the first.
5. `pacing`: `gap_ms` 2000 or more, `per_hour` 100 or less, `timeout_ms` 20000, unless the site's own rules say otherwise.
6. This guide is for sites anyone can search without an account: `"private": false` and `"sign_in": {"type": "none"}`. For a site with an account, read [Sites with an account](#sites-with-an-account) first. Never put an API key, cookie, user name, password or passkey in the card or the sample.
7. `title` and one of `link` or `hash` are required. Add `size`, `seeders`, `leechers`, `date` and `info` when the site has them.
8. `maintainers` is the person's GitHub name. Ask for it.
9. Keep the `$schema` line as it is.
10. Write `card.json` only. The commands below make the other files and the README's row.
11. Check that the site's rules allow programs to search it. If they forbid it, stop and say so: that site gets no card. If you can't find a rule, tell the person to say so in the pull request.

## The card

```json
{
  "$schema": "../../docs/template/card.schema.json",
  "format": 1,
  "id": "example",
  "name": "Example",
  "about": "One short line about what the site has.",
  "languages": ["en"],
  "kinds": ["movie", "tv"],
  "private": false,
  "addresses": ["https://example.org"],
  "sign_in": {"type": "none"},
  "pacing": {"gap_ms": 2000, "per_hour": 100, "timeout_ms": 20000},
  "search": {"path": "/api/search?q={text}&cat={category}"},
  "categories": {"movie": ["1"], "tv": ["2"]},
  "reader": {
    "type": "json",
    "items": "results",
    "fields": {"title": "name", "hash": "info_hash", "size": "size", "seeders": "seeders", "date": "added"}
  },
  "maintainers": ["their-github-name"]
}
```

- `kinds`: any of `movie`, `tv`, `music`.
- `search`: `method` `GET` (default) or `POST`; `path` after the host; for POST only, a JSON `body`; optional `headers`. A form can't be sent.
- `latest` (optional): same shape as `search`, for the site's newest list without words. Add it when the site has one: it is how HolyArrs finds new releases without searching.
- `categories` (optional): the site's own ids, only for kinds in `kinds`. They fill `{category}` (first) and `{categories}` (all). Leave it out when the site has none, and take `{category}` out of the path.
- `search_text` (optional): what `{text}` holds. Left out, the title with the year or the episode (`Show S01E05`). `title`: the title alone. `episode_number`: `Show 05`, for anime sites. `imdb`: the IMDb id, else the title; fill the `imdb` field too, because HolyArrs drops results with another id. For music, `{text}` is the artist and the album.

### Slots

`{text}` `{imdb}` (tt0111161) `{imdb_number}` (0111161) `{category}` `{categories}`. Use no others: HolyArrs leaves them empty. Only a card for a site with an account also uses `{cookie}`. `search` needs `{text}` or `{imdb}`. A query pair whose slot is empty is left out. In a POST body, a string that is only a slot sends category ids as numbers, `{categories}` as a list and the rest as text; an empty one removes its key. Use `{imdb}` there, not `{imdb_number}`, which loses its zeros.

### Readers

- `json`: `items` is the path to the list. `*` goes into every entry of a list or object (`data.movies.*.torrents`). In fields, `a.b` goes down and `^name` reads from the entry one list up.
- `rss`: no `items`. Fields name a child without its prefix (`seeders` for `<nyaa:seeders>`), `enclosure@url` for an attribute, `attr:NAME` for `<torznab:attr name="NAME" value="..."/>`.
- `html`: `items` is the CSS selector of one result row. Fields are selectors inside the row; `&` is the row. Add `"attr": "href"` for an attribute. Supported: tag, `#id`, `.class`, `[a]`, `[a=v]`, `[a*=v]`, `[a^=v]`, `[a$=v]`, `:first-child`, `:last-child`, `:nth-child(n)`, space and `>`. Nothing else, except `:nth-last-child(n)` on a format `2` card.

### Field forms

- `"name"`: a path, child or selector.
- `"{^title} ({^year}) {quality}"`: a template. `{x|a=A,b=B}` swaps values and drops the rest.
- `{"from": "...", "else": "second path", "attr": "...", "re": "pattern with one (group)", "map": {"from": "to"}}`. Use only the keys you need. `else` is read when `from` gives nothing, and `attr` is for `html`. Write the left side of `map` and of `a=A` in lowercase.

The field names are `title`, `link`, `hash`, `info`, `size`, `seeders`, `leechers`, `grabs`, `date`, `category`, `imdb`, `id` and `language`.

Values are read for you: sizes like `1.4 GiB`, counts like `1,204`, unix or written dates, hashes in hex or base32, and relative links. Do not add patterns for these. Ages like `3 days ago`, sizes like `2 Go` and counts like `1 204` or `1.204` need `"format": 2`.

### Reader settings

All optional, beside `type` and `fields`:

- `date_order`: `"mdy"` when the site writes `12/31/2025`. Day first when left out.
- `trackers`: a list of tracker addresses. HolyArrs builds a magnet from the hash with them and uses it before the link.
- `magnet_name`: `true` to take the title from the magnet's name.
- `skip_categories`: drop results of these categories.
- `need_size`: `true` to drop rows with no size. Needs `"format": 2`.
- `blocked_if`: words on the page that mean a bot check or a block.

## When you're done

Tell the person to run these, and to fix anything they report before opening the pull request:

```sh
go run -C .github/scripts ./cardtry -q "<a well-known title>" indexers/<id>
go run -C .github/scripts ./cardtry -q "<a well-known title>" -save indexers/<id>
go run -C .github/scripts ./cardcheck
```

The first command shows what the card finds. The second saves the site's answer as the card's test and adds the site to the README's list. The last must end with `0 with problems`. Then they commit the site's folder and `README.md`, one site per pull request.

If they don't have Go, they can paste the card into https://holyarrs.com/add-ons/indexers/submit/ instead. That page checks the card in the browser, makes its test from the answer they saved, and opens the pull request.

If the site shows a bot check, don't try to get around it. Suggest [Ask for a site](https://github.com/HolyArrs/HolyArrs-Indexers/issues/new?template=request-a-site.yml) and say so there.

## Sites with an account

Don't start with a card. Suggest [Ask for a site](https://github.com/HolyArrs/HolyArrs-Indexers/issues/new?template=request-a-site.yml) first, so we can agree on the site before anyone writes its card.

- **The person has an account:** once we agree on the site, they save one real answer themselves and take out everything personal. You write the card from that. For a site with a Torznab or Newznab API, or one that runs UNIT3D, write the short format 2 card in [how indexers work](https://raw.githubusercontent.com/HolyArrs/HolyArrs-Indexers/main/docs/how-indexers-work.md) under "Sites read by type"; it has no sample. For other sites HolyArrs 1.4.1 and newer signs in with their browser cookie: `"private": true`, `"sign_in": {"type": "cookie"}`, and the header `"Cookie": "{cookie}"` in `search` and `latest`. Write `{cookie}` as it is, and never ask for the cookie itself or a password. Add `signed_out_if`: words the site shows only when you are signed out. The [TorrentDay card](https://raw.githubusercontent.com/HolyArrs/HolyArrs-Indexers/main/indexers/torrentday/card.json) is an example. The person runs `cardtry` in their own terminal, so you never see the cookie, and pastes back only the results. `-save` doesn't work here; the steps are in [making indexers](https://raw.githubusercontent.com/HolyArrs/HolyArrs-Indexers/main/docs/making-indexers.md). A site with no lasting cookie can use `"type": "password"` in a format 2 card instead. `cardtry` can't try that one; see "Sites with a password" in how indexers work.
- **Nobody can open the site:** stop after the request. Cards marked "Experimental" are for sites like that, and only the HolyArrs team adds them. Don't write one, and don't make up a page to test with.
