<div align="center">

# tiktok-wrapped

**Your TikTok year in review, right in the terminal.**

A "Wrapped"-style slideshow built from TikTok's own data export. It runs entirely offline, and your data never leaves your machine.

[![CI](https://github.com/lulinretrograde/tiktok-wrapped/actions/workflows/ci.yml/badge.svg)](https://github.com/lulinretrograde/tiktok-wrapped/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/lulinretrograde/tiktok-wrapped?color=FE2C55)](https://github.com/lulinretrograde/tiktok-wrapped/releases/latest)
[![Go version](https://img.shields.io/github/go-mod/go-version/lulinretrograde/tiktok-wrapped?color=25F4EE)](go.mod)
[![Go Report Card](https://goreportcard.com/badge/github.com/lulinretrograde/tiktok-wrapped)](https://goreportcard.com/report/github.com/lulinretrograde/tiktok-wrapped)
[![License: MIT](https://img.shields.io/badge/license-MIT-white)](LICENSE)

<img src="docs/screenshots/slide-1.png" alt="Intro slide" width="720">

</div>

## Features

- **12 animated slides**: numbers count up and bars grow as you swipe through.
- **Watch habits**: videos watched, estimated hours, binge sessions, streaks, and your biggest day.
- **When you scroll**: hour-of-day, weekday and month charts, plus a verdict such as *night owl* or *early bird*.
- **Engagement**: likes, favourites, reposts, shares and how you share.
- **Your voice**: comment count, favourite words and emoji, your longest comment, and top searches.
- **Your people**: DM bestie, top chats, what you type most, and followers.
- **Beyond the feed**: LIVEs, gifts, ads you tapped, TikTok Shop orders and devices.
- **A personality card at the end** to screenshot and share.
- **Reads the download directly**: point it at TikTok's `.zip` or the extracted `.json`.
- **Private by design**: no network access. It only reads the file you point it at.

## Screenshots

<table>
  <tr>
    <td><img src="docs/screenshots/slide-2.png" alt="Videos watched"></td>
    <td><img src="docs/screenshots/slide-3.png" alt="Biggest day and longest binge"></td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/slide-4.png" alt="Hour of day chart"></td>
    <td><img src="docs/screenshots/slide-5.png" alt="Weekday and month charts"></td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/slide-8.png" alt="Top searches"></td>
    <td><img src="docs/screenshots/slide-9.png" alt="DM stats"></td>
  </tr>
</table>

<div align="center"><img src="docs/screenshots/slide-12.png" alt="Summary card" width="640"></div>

<sub>The screenshots use the synthetic demo data in <code>testdata/</code>, not a real account.</sub>

## Installation

**Prebuilt binaries** for macOS, Linux and Windows are on the [releases page](https://github.com/lulinretrograde/tiktok-wrapped/releases/latest).

**With Go** (1.27+):

```sh
go install github.com/lulinretrograde/tiktok-wrapped@latest
```

**From source:**

```sh
git clone https://github.com/lulinretrograde/tiktok-wrapped.git
cd tiktok-wrapped
make build
```

## Getting your data

1. In the TikTok app, open **Profile → ☰ → Settings and privacy → Account → Download your data**.
2. Choose **JSON** as the file format and **All data**, then request the file.
3. When it's ready (this can take a few days), download it. You get a `.zip` containing `user_data_tiktok.json`. You don't need to unzip it.

## Usage

```sh
tiktok-wrapped ~/Downloads/TikTok_Data.zip            # the zip straight from TikTok
tiktok-wrapped ~/Downloads/user_data_tiktok.json      # or the extracted JSON
```

With no argument, it looks for `user_data_tiktok.json` or `user_data_tiktok.zip` in the current folder.

Want to try it first? Run it on the demo data: `make run`

| Key | Action |
|---|---|
| `→` `space` `l` `enter` | next slide |
| `←` `h` `backspace` | previous slide |
| `g` / `G` | first / last slide |
| mouse click | left third goes back, anywhere else goes forward |
| `q` `esc` `ctrl+c` | quit |

### Flags

| Flag | Default | Description |
|---|---|---|
| `-year N` | latest year in the export | Year to wrap. `0` covers all time. |
| `-tz ZONE` | system timezone | Timezone for hour and day stats, e.g. `Europe/Berlin`. The export stores UTC. |
| `-print` | off | Print slides to stdout instead of the interactive view. |
| `-slide N` | all | With `-print`, print only slide `N`. |
| `-version` | | Print the version. |

## How the numbers are calculated

- **Watch time** is an estimate, because the export doesn't include video lengths. The gap between two consecutive videos counts as viewing time, capped at 3 minutes per video. A gap of more than 30 minutes starts a new session.
- **Watch history** in the export may not cover the whole year, so treat the totals as a lower bound. The *videos watched* slide shows the exact date range.
- **Top words** skip common English and German filler words, and DM words skip shared links.

## Development

```sh
make run          # open the demo
make test         # go test -race -cover
make lint         # gofmt + go vet
make sample       # regenerate testdata/sample_export.json
make screenshots  # regenerate docs/screenshots (needs charmbracelet/freeze)
```

See [CONTRIBUTING.md](CONTRIBUTING.md). Releases are built by [GoReleaser](https://goreleaser.com) whenever a `v*` tag is pushed.

## Built with

[Bubble Tea](https://github.com/charmbracelet/bubbletea) · [Lip Gloss](https://github.com/charmbracelet/lipgloss) · [freeze](https://github.com/charmbracelet/freeze) (screenshots)

## License

[MIT](LICENSE). This is an independent project and is not affiliated with, endorsed by or sponsored by TikTok or ByteDance.
