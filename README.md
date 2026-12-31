<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/banner-indexers-light.gif">
    <img src="docs/assets/banner-indexers-dark.gif" alt="HolyArrs Indexers: the sites HolyArrs searches, one small card each" width="100%">
  </picture>
</p>

<p align="center"><a href="https://holyarrs.com"><picture><source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/HolyArrs/.github/main/profile/btn-site-dark.png"><img src="https://raw.githubusercontent.com/HolyArrs/.github/main/profile/btn-site-light.png" height="34" alt="HolyArrs.com" /></picture></a>&nbsp;<a href="https://holyarrs.com/roadmap/"><picture><source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/HolyArrs/.github/main/profile/btn-roadmap-dark.png"><img src="https://raw.githubusercontent.com/HolyArrs/.github/main/profile/btn-roadmap-light.png" height="34" alt="Roadmap" /></picture></a>&nbsp;<a href="https://holyarrs.com/whats-new/"><picture><source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/HolyArrs/.github/main/profile/btn-news-dark.png"><img src="https://raw.githubusercontent.com/HolyArrs/.github/main/profile/btn-news-light.png" height="34" alt="What's new" /></picture></a>&nbsp;<a href="https://community.holyarrs.com"><picture><source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/HolyArrs/.github/main/profile/btn-community-dark.png"><img src="https://raw.githubusercontent.com/HolyArrs/.github/main/profile/btn-community-light.png" height="34" alt="Community" /></picture></a></p>

<p align="center">
  <a href="https://api.holyarrs.com/addons/indexers/stats.json"><img src="https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fapi.holyarrs.com%2Faddons%2Findexers%2Fstats.json&query=%24.indexers.servers&label=servers&color=e5484d&style=flat-square" alt="servers"></a>
  <a href="#list"><img src="https://img.shields.io/badge/sites-39-24292f?style=flat-square" alt="sites: 39"></a>
  <img src="https://img.shields.io/badge/HolyArrs-1.4.7%2B-555?style=flat-square" alt="HolyArrs: 1.4.7+">
  <a href="LICENSE"><img src="https://img.shields.io/badge/licence-AGPL--3.0-3b82f6?style=flat-square" alt="Licence: AGPL-3.0"></a>
</p>

<h3 align="center">Sites for HolyArrs to search. Each one is a small card, with no code in it.</h3>

<p align="center"><a href="https://github.com/HolyArrs/HolyArrs">HolyArrs</a> is one self-hosted app for finding, downloading and organising films, shows and music. Site cards tell it where to look.</p>

<p align="center">
  <a href="#use">Install</a> ·
  <a href="#list">Available sites</a> ·
  <a href="#what">How it works</a> ·
  <a href="#reach">Updates</a> ·
  <a href="#make">Contributing</a> ·
  <a href="#help">Help</a>
</p>

<a id="use"></a>
> [!NOTE]
> **HolyArrs is young and still in beta.** Run it next to your current setup and tell us what breaks on [Discord](https://discord.com/invite/mthsvesKpC) or in [an issue](https://github.com/HolyArrs/HolyArrs-Indexers/issues/new/choose).

## 📦 Install

Needs HolyArrs 1.4.7 or newer, which checks for card fixes once a day.

HolyArrs gets these sites from the signed list made in this repo. You don't install anything from here, and you don't need a separate indexer app for them. A site that was just added shows up by itself in HolyArrs 1.4.16 or newer (1.4.21 for a format `2` card), unless it needs a change in HolyArrs first.

1. Open **Settings › Indexers** and press **Add an Indexer**.
2. Set **Kind of feed** to **Built-in site** and pick the site.
3. Press **Save**. HolyArrs tests it right away.

The full steps are in [Built-in sites](https://docs.holyarrs.com/downloads/built-in-sites/), and the [indexers page](https://holyarrs.com/add-ons/indexers/) shows which sites answer right now.

<details>
<summary><b>Questions people ask</b></summary>

- **A site stopped working?** HolyArrs checks for card fixes once a day, so most fixes reach you on their own. If it stays broken, [open a report](https://github.com/HolyArrs/HolyArrs-Indexers/issues/new/choose).
- **The site I want isn't here?** [Ask for a site](https://github.com/HolyArrs/HolyArrs-Indexers/issues/new?template=request-a-site.yml), or add it yourself with the steps under [Contributing](#make).

</details>

<a id="list"></a>
<a id="sites"></a>
## 🗂️ Available sites

<!-- sites:start -->
<a href="indexers/"><picture><source media="(max-width: 600px) and (prefers-color-scheme: light)" srcset="docs/assets/indexers-light-narrow.svg"><source media="(max-width: 600px)" srcset="docs/assets/indexers-dark-narrow.svg"><source media="(prefers-color-scheme: light)" srcset="docs/assets/indexers-light.svg"><img src="docs/assets/indexers-dark.svg" width="100%" alt="Sites you can search"></picture></a>

<details>
<summary><b>See all 39 sites</b></summary>

<a href="indexers/"><picture><source media="(max-width: 600px) and (prefers-color-scheme: light)" srcset="docs/assets/indexers-more-light-narrow.svg"><source media="(max-width: 600px)" srcset="docs/assets/indexers-more-dark-narrow.svg"><source media="(prefers-color-scheme: light)" srcset="docs/assets/indexers-more-light.svg"><img src="docs/assets/indexers-more-dark.svg" width="100%" alt="More sites"></picture></a>

</details>

<details>
<summary><sub>As a table</sub></summary>

| Site | What's on it | For | Access | Reader |
|---|---|---|---|---|
| [1337x](indexers/1337x/card.json) | A large public torrent index for films, shows and music. | Movies, Shows, Music | Open | `html` |
| [ACG.RIP](indexers/acgrip/card.json) | Anime, music and games from Chinese and Japanese groups. | Movies, Shows | Open | `rss` |
| [Bangumi Moe](indexers/bangumimoe/card.json) | Anime releases from Chinese and Japanese groups, tagged by show. | Movies, Shows | Open | `json` |
| [BigFANGroup](indexers/bigfangroup/card.json) | A Russian public tracker for films, shows and music. | Movies, Shows, Music | Open | `html` |
| [DrunkenSlug](indexers/drunkenslug/card.json) | Experimental. Usenet indexer for movies, shows and music. | Movies, Shows, Music | Closed | `newznab` |
| [EZTV](indexers/eztv/card.json) | TV episodes, found by the show's IMDb id. | Shows | Open | `json` |
| [Girotorrent](indexers/girotorrent/card.json) | Experimental. Private tracker in Italian for movies, shows and music. | Movies, Shows, Music | Closed | `html` |
| [GreatPosterWall](indexers/greatposterwall/card.json) | Experimental. Private movie tracker. Needs your browser cookie. | Movies | Closed | `json` |
| [HD-Space](indexers/hd-space/card.json) | Experimental. Private tracker for movies, shows and music. | Movies, Shows, Music | Closed | `html` |
| [Il Corsaro Blu](indexers/ilcorsaroblu/card.json) | Experimental. Semi-private tracker in Italian for movies, shows and music. | Movies, Shows, Music | Closed | `html` |
| [ImmortalSeed](indexers/immortalseed/card.json) | Experimental. Private tracker for movies, shows and music. | Movies, Shows, Music | Closed | `html` |
| [Internet Archive](indexers/internetarchive/card.json) | Public domain and freely shared films, shows and music from archive.org. | Movies, Shows, Music | Open | `json` |
| [IPTorrents](indexers/iptorrents/card.json) | A large private tracker. You sign in with your own account. | Movies, Shows, Music | Closed | `rss` |
| [IPTorrents (cookie)](indexers/iptorrents-cookie/card.json) | IPTorrents, signed in with your browser cookie. | Movies, Shows, Music | Closed | `html` |
| [Knaben](indexers/knaben/card.json) | Searches many public torrent sites at once and answers with one list. | Movies, Shows, Music | Open | `json` |
| [Lat-Team](indexers/lat-team/card.json) | Experimental. Private tracker in Spanish for movies, shows and music. Asks for 7 days of seeding. | Movies, Shows, Music | Closed | `unit3d` |
| [LimeTorrents](indexers/limetorrents/card.json) | A public torrent index with verified uploads and health scores. | Movies, Shows, Music | Open | `rss` |
| [Mikan](indexers/mikan/card.json) | Anime releases from Chinese subtitle groups, by season. | Movies, Shows | Open | `rss` |
| [NinjaCentral](indexers/ninjacentral/card.json) | Experimental. Usenet indexer for movies, shows and music. | Movies, Shows, Music | Closed | `newznab` |
| [Nyaa](indexers/nyaa/card.json) | The largest public tracker for anime, in many languages. | Movies, Shows | Open | `rss` |
| [Nzb.life](indexers/nzb-life/card.json) | Experimental. Formerly NZB.su. Usenet indexer for movies, shows and music. | Movies, Shows, Music | Closed | `newznab` |
| [NZBFinder](indexers/nzbfinder/card.json) | Experimental. Usenet indexer for movies, shows and music. | Movies, Shows, Music | Closed | `newznab` |
| [NZBgeek](indexers/nzbgeek/card.json) | Experimental. Usenet indexer for movies, shows and music. | Movies, Shows, Music | Closed | `newznab` |
| [NzbPlanet](indexers/nzbplanet/card.json) | Experimental. Usenet indexer for movies, shows and music. | Movies, Shows, Music | Closed | `newznab` |
| [Orpheus](indexers/orpheus/card.json) | Experimental. Private music tracker. Needs an API key. | Music | Closed | `json` |
| [Redacted](indexers/redacted/card.json) | Experimental. Private music tracker. Needs an API key. | Music | Closed | `json` |
| [SceneTime](indexers/scenetime/card.json) | Experimental. Private tracker for movies, shows and music. | Movies, Shows, Music | Closed | `torznab` |
| [SpeedApp](indexers/speedapp/card.json) | Experimental. Private tracker for movies, shows and music. | Movies, Shows, Music | Closed | `torznab` |
| [SportsCult](indexers/sportscult/card.json) | Experimental. Private tracker for sports events and sports documentaries. | Movies, Shows | Closed | `html` |
| [SubsPlease](indexers/subsplease/card.json) | New anime episodes with English subtitles, usually within hours of airing. | Shows | Open | `json` |
| [The Pirate Bay](indexers/thepiratebay/card.json) | The oldest big public torrent index, searched through its own API. | Movies, Shows, Music | Open | `json` |
| [Tokyo Toshokan](indexers/tokyotoshokan/card.json) | A long-running public index of Japanese releases and fansubs. | Movies, Shows | Open | `rss` |
| [Torrent9](indexers/torrent9/card.json) | A French public torrent site for films and shows. | Movies, Shows | Open | `html` |
| [TorrentDay](indexers/torrentday/card.json) | Private tracker for movies, shows and music. | Movies, Shows, Music | Closed | `json` |
| [TorrentDownload](indexers/torrentdownload/card.json) | A public torrent search that gathers results from many sites. | Movies, Shows, Music | Open | `html` |
| [Torrenteros](indexers/torrenteros/card.json) | Experimental. Private tracker in Spanish for movies, shows and music. | Movies, Shows, Music | Closed | `unit3d` |
| [TorrentLeech](indexers/torrentleech/card.json) | Private tracker for movies, shows and music. | Movies, Shows, Music | Closed | `json` |
| [TorrentsCSV](indexers/torrentscsv/card.json) | An open database of torrents that anyone can search or download. | Movies, Shows, Music | Open | `json` |
| [YTS](indexers/yts/card.json) | Small, good-quality movie encodes, searchable by name or IMDb id. | Movies | Open | `json` |

</details>
<!-- sites:end -->

**Experimental** means testing is needed: we couldn't try the site ourselves. If you have an account there, check its rules first, then tell us on the [HolyArrs Community](https://community.holyarrs.com/c/help/6) if it works.

Before 1.4.21, HolyArrs read nine of these sites with code of its own: The Pirate Bay, 1337x, LimeTorrents, TorrentDownload, Torrent9, Tokyo Toshokan, Bangumi Moe, BigFANGroup and IPTorrents. Those versions skip the nine cards and keep reading the sites their own way.

Want one that isn't here? [Ask for a site](https://github.com/HolyArrs/HolyArrs-Indexers/issues/new?template=request-a-site.yml), or [add it yourself](#make).

<a id="what"></a>
## 🧩 How it works

A card is one `.json` file, up to 32 KB. It says where the site is, how to ask it, and where each value sits in its answer.

<p align="center">
  <picture>
    <source media="(max-width: 600px) and (prefers-color-scheme: light)" srcset="docs/assets/card-search-light-narrow.svg">
    <source media="(max-width: 600px)" srcset="docs/assets/card-search-dark-narrow.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/card-search-light.svg">
    <img src="docs/assets/card-search-dark.svg" width="100%" alt="How HolyArrs searches a site with a card: 1. Your search, a title or its IMDb id. 2. The request, with the slots of the card filled in. 3. The answer of the site, as JSON, RSS or a web page. 4. The results: title, link or hash, size, seeders, leechers and date.">
  </picture>
</p>

HolyArrs has three readers built in, and a card picks one:

| Reader | For |
|---|---|
| `json` | JSON APIs |
| `rss` | RSS and Torznab feeds |
| `html` | Result pages |

Every card sets the least time between two calls and the most calls an hour, so HolyArrs stays gentle with the site. All fields, slots and readers are in [how indexers work](docs/how-indexers-work.md).

A site with a sign-in can have a card too, when your browser cookie is enough, as with TorrentDay, with an API key, as with Redacted (HolyArrs 1.4.21 or newer), or with your user name and password (HolyArrs 1.4.21 or newer). A password stays in your own HolyArrs and never goes to us. For a site with a sign-in or a bot check, [ask for the site](https://github.com/HolyArrs/HolyArrs-Indexers/issues/new?template=request-a-site.yml) first and say which it is.

<a id="reach"></a>
<a id="journey"></a>
## 🔏 Updates

<p align="center">
  <picture>
    <source media="(max-width: 600px) and (prefers-color-scheme: light)" srcset="docs/assets/card-journey-light-narrow.svg">
    <source media="(max-width: 600px)" srcset="docs/assets/card-journey-dark-narrow.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/card-journey-light.svg">
    <img src="docs/assets/card-journey-dark.svg" width="100%" alt="How a card reaches your HolyArrs: 1. Your pull request with one site. 2. Our check reads every card again, offline. 3. We read the card. 4. All cards become one signed list. 5. HolyArrs 1.4.7 or newer fetches the list once a day and checks the signature. 6. Changes to how a site is searched and read are live within a day; so are new sites on HolyArrs 1.4.16 or newer; a site you already added keeps its address and pacing.">
  </picture>
</p>

Every card ships with one saved answer from its site and the results it must give. For an experimental card the answer is a page we made ourselves. A change that breaks a card shows up in the check, before it's merged.

<a id="make"></a>
## 🛠️ Contributing

You need [Go](https://go.dev/dl/) 1.27 or newer, and about fifteen minutes for a site with an API.

1. Fork this repo and clone your fork.
2. Copy [docs/template/card.json](docs/template/card.json) to `indexers/<id>/card.json` and fill it in.
3. Try it on the real site:
   ```sh
   go run -C .github/scripts ./cardtry -q "big buck bunny" indexers/<id>
   ```
4. When the results look right, save the answer as the card's test, then check every card:
   ```sh
   go run -C .github/scripts ./cardtry -q "big buck bunny" -save indexers/<id>
   go run -C .github/scripts ./cardcheck
   ```
5. Commit your site's folder and `README.md`, where `-save` added its row. Open one pull request per site.

With a coding assistant? Paste this prompt into it:

```text
Read https://raw.githubusercontent.com/HolyArrs/HolyArrs-Indexers/main/docs/for-ai-assistants.md and help me make a HolyArrs site. My idea: ...
```

<p align="center"><a href="docs/making-indexers.md"><img src="https://img.shields.io/badge/step%20by%20step-making%20sites-3b82f6?style=for-the-badge" alt="Making sites, step by step"></a>&nbsp;<a href="docs/how-indexers-work.md"><img src="https://img.shields.io/badge/reference-how%20sites%20work-555?style=for-the-badge" alt="How sites work"></a></p>

> [!TIP]
> **Questions about sites?** Ask us here.
>
> | | |
> |:---:|---|
> | <a href="https://community.holyarrs.com/c/help/6"><img src="https://img.shields.io/badge/community-ask-3b82f6?style=flat-square&logo=discourse&logoColor=white" alt="HolyArrs Community"></a> | Ask on the [HolyArrs Community](https://community.holyarrs.com/c/help/6) |
> | <a href="https://discord.com/invite/mthsvesKpC"><img src="https://img.shields.io/badge/discord-join-5865F2?style=flat-square&logo=discord&logoColor=white" alt="Discord"></a> | Quick chat on [Discord](https://discord.com/invite/mthsvesKpC) |
> | <a href="https://reddit.com/r/HolyArrs"><img src="https://img.shields.io/badge/r%2FHolyArrs-join-ff4500?style=flat-square&logo=reddit&logoColor=white" alt="r/HolyArrs"></a> | Follow along on [r/HolyArrs](https://reddit.com/r/HolyArrs) |

<a id="help"></a>
## 🆘 Help

- Questions: [Community Help](https://community.holyarrs.com/c/help/6). Ideas: [Feature ideas](https://community.holyarrs.com/c/feature-ideas/10).
- A site finds nothing or fails: [report a site](https://github.com/HolyArrs/HolyArrs-Indexers/issues/new?template=report-a-site.yml).
- Security problems: report them privately, as the [security policy](https://github.com/HolyArrs/HolyArrs-Indexers/security/policy) explains.
- HolyArrs itself: [the main repo](https://github.com/HolyArrs/HolyArrs/issues).

<details>
<summary><b>What's in here</b></summary>

```
indexers/<id>/         one folder per site: card.json, one saved answer
                    (sample.json, .xml or .html) and expected.json
docs/               the guides, plus template/ with the starter card and its rules
.github/scripts/      cardtry tries a card and cardcheck checks them all;
                    bundle and sign make the list HolyArrs downloads
.github/worker/     the page at holyarrs.com/add-ons/indexers
.github/workflows/  the check, the signing and the page's deploy
```

</details>

## Licence

[AGPL-3.0](LICENSE), same as HolyArrs.
