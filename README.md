<p align="center">
  <img src="docs/images/logo.svg" width="128" alt="Quartzite logo: a quartz crystal drawn as a constellation">
</p>

<h1 align="center">Quartzite</h1>

<p align="center">
  A knowledge base you share with your AI agent:<br>
  your Obsidian notes, plus a space your agent writes into.
</p>

## If you use Obsidian, you know most of this

A folder of markdown, `[[wikilinks]]`, backlinks, a graph of how your notes
connect. Quartzite keeps all of that and adds what an AI agent needs:

- **A write API.** Your agent creates, edits and renames documents over HTTP.
  Renaming rewrites the links that point at it, so nothing rots.
- **Documents that aren't just markdown.** A document can be an HTML page, a
  chart, or a small interactive app with its own scripts and assets.
- **Broken links as a to-do list.** A link to a note that doesn't exist yet
  isn't an error. The dashboard counts them, so you can see what's left to write.

<p align="center">
  <img src="docs/images/graph.svg" alt="A knowledge graph drawn as a night sky: pale blue stars are your notes, gold constellations are documents written in Quartzite, linked into them">
</p>

## Your vault stays yours

Point Quartzite at your Obsidian vault and it reads and links your notes, but
never writes them. New writing, yours or your agent's, goes into a separate
folder, the **store**.
Both show up in one graph and one search.

Keep the two apart: don't point the store and the vault at the same folder,
and don't put a link inside the store that leads into your vault. The details
are in [docs/architecture.md](docs/architecture.md#the-vault-is-read-only).

## Get started

**Windows.** Paste this into PowerShell. It installs the app, and updates it when
you run it again:

```
irm https://github.com/bachittle/quartzite/releases/latest/download/install.ps1 | iex
```

Then open Quartzite from the Start menu, and pick your notes with **Notes
folder…** at the top right. It runs for as long as its window is open.

**Mac and Linux.** The same with this, in a terminal:

```
curl -fsSL https://github.com/bachittle/quartzite/releases/latest/download/install.sh | sh
```

Start it with your notes, then open <http://localhost:5003>:

```
quartzite -vault ~/path/to/vault
```

Leave out `-vault` to run it without any notes of your own. What you and your
agent write goes in `~/quartzite-store`, with a Welcome document to start from.
Port taken? Add `-addr 127.0.0.1:5004`.

### Or let Claude Code do it

Paste this into Claude Code:

> Install Quartzite from https://github.com/bachittle/quartzite, following
> "Setting it up for someone" in its AGENTS.md, and run it with my Obsidian
> vault at `~/path/to/vault` as the read-only vault.

<details>
<summary>Download it by hand, or build it from source</summary>

**By hand:** the [latest release](https://github.com/bachittle/quartzite/releases/latest)
has a download for Windows and for each kind of Mac and Linux computer. On
Windows, unpack the zip and open `Quartzite.exe`. It is not signed, so Windows
asks first: choose *More info*, then *Run anyway*.

The others hold one program, and that is the whole install. macOS stops programs that came through a browser
and are not signed by Apple; this lets it run:

```
xattr -d com.apple.quarantine ./quartzite
```

**From source:** you need [Go](https://go.dev/dl/) 1.26 or newer (`brew install
go` on a Mac). On Windows this makes the program without the app around it.

```
git clone https://github.com/bachittle/quartzite
cd quartzite
go build -o quartzite ./cmd/quartzite
./quartzite -vault ~/path/to/vault
```

Run from a clone, it keeps its store in the clone, at `./store`.

</details>

## What to ask your agent next

- *"Read docs/api.md, then write a note about this week's work that links to
  my notes on it."*
- *"Make an interactive page that explains how my notes on X fit together."*
- *"Find everything that links to my note on Y and summarize it in a new note."*

Leave the browser open while it works. The dashboard updates live as documents
land.

## Not there yet

There is no graph view in the app yet, and no editing in the browser. Keep
writing in Obsidian; Quartzite picks up your changes within a few seconds.

## Going deeper

- [docs/architecture.md](docs/architecture.md): how the store, vault, documents,
  links and viewers work, and where the code lives.
- [docs/api.md](docs/api.md): every endpoint, with examples, and the protocol
  documents use to talk to the app.
- [CHANGELOG.md](CHANGELOG.md): what is new in each release.
- [AGENTS.md](AGENTS.md): rules for agents (and people) changing the code.

## License

MIT. See [LICENSE](LICENSE).
