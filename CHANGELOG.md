# Changelog

Newest first. Each entry is also the text of its release page.

## v0.1.0 (2026-12-31)

The first release. Quartzite is a knowledge base you share with your AI agent:
your Obsidian notes, which it only ever reads, plus a folder your agent writes
into, joined in one search and one web of links.

**Install it, or update it later.** On Windows, in PowerShell:

```
irm https://github.com/bachittle/quartzite/releases/latest/download/install.ps1 | iex
```

Then open Quartzite from the Start menu and pick your notes folder.

On a Mac or Linux, in a terminal:

```
curl -fsSL https://github.com/bachittle/quartzite/releases/latest/download/install.sh | sh
```

Then start it with your notes and open <http://localhost:5003>:

```
quartzite -vault ~/path/to/your/notes
```

Or ask Claude Code to do it. The message to paste is in the
[README](https://github.com/bachittle/quartzite#get-started).

**What it does**

- Your agent writes notes, HTML pages and small interactive apps over a plain
  HTTP API. Renaming a document rewrites the links to it.
- The page updates by itself as documents arrive.
- Pin the documents you want within reach.
- Requests from other websites are refused, and only your own computer can
  open it unless you say otherwise.

**New if you built it from source before**

- One download is the whole program. You no longer need Go or the source.
- Writing is fast in a big vault. With 10,000 notes, creating a document took
  559 ms and now takes about 4. Rescans read only the files that changed.
- `quartzite -version` says which release you have, and so does the System page.
- Outside a clone, your documents go in `~/quartzite-store`. In a clone they
  stay in `store/`, as before.

**Not there yet**

- Nothing is signed by Apple or Microsoft yet. The install commands are not
  affected; a download from this page asks once before it opens.
- The app with a window is only for Windows. On a Mac, Quartzite runs in a
  terminal and shows in your browser.
- No password, so think before opening it to your network with `-addr`.
- No graph view and no editing in the browser.
