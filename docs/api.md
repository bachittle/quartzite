# API

Everything an agent needs to read and write Quartzite over HTTP. The server
listens on `localhost:5003` by default. For how the pieces fit together, see
[architecture.md](architecture.md).

## Endpoints

| method | path | notes |
|---|---|---|
| `GET` | `/api/docs` | `?source=store\|vault&kind=&format=&limit=&sort=modified` |
| `POST` | `/api/docs` | `{title, format, content}` or `{title, files:{...}}` for a bundle |
| `GET` | `/api/docs/{id}` | doc + content + resolved links + backlinks + viewer |
| `PUT` | `/api/docs/{id}` | `{content, file?}` — `file` targets one file in a bundle |
| `PATCH` | `/api/docs/{id}` | `{title}` — retitles and rewrites inbound links; `{archived}` hides or restores; `{pinned}` pins or unpins |
| `DELETE` | `/api/docs/{id}` | store only; vault returns 403 |
| `GET` | `/api/docs/{id}/raw` | raw bytes |
| `GET` | `/api/docs/{id}/backlinks` | inbound refs |
| `GET` | `/api/pins` | pinned documents, in order |
| `PUT` | `/api/pins` | `{ids}` — reorders the pins; never adds or removes one |
| `GET` | `/api/search?q=` | title > tag > path > body ranking |
| `GET` | `/api/stats`, `/api/metrics`, `/api/viewers` | dashboard data |
| `GET` | `/api/health` | `{status, version, docs, time}` — is the server up, and which release |
| `POST` | `/api/reindex` | force a rescan |
| `GET` | `/api/events` | SSE: `doc:created`, `doc:updated`, `doc:renamed`, `doc:deleted`, `doc:archived`, `doc:unarchived`, `pins`, `index` |
| `GET` | `/d/{id}/...` | serve a document and its assets |

Writes only ever touch the store. Vault documents answer 403 to a `PATCH`
that retitles and to `DELETE`, and 404 to `PUT`. Archiving and pinning work on
both: that state is kept beside the store, not in the document.

## Who can call it

There is no login, so Quartzite is careful about where requests come from:

- It listens on `127.0.0.1` only. `-addr :5003` opens it to your network, where
  anyone who can reach it can read and write everything.
- Requests that another website makes through your browser are refused. Programs
  such as `curl` and agents are not affected.
- It answers to IP addresses, `localhost` and local network names. Behind a
  domain name, start it with `-allow-host notes.example.com`.
- A document opened at `/d/{id}/` runs in the same sandbox as in the reader. To
  let one use the API or the microphone there, name it: `-trust artifacts/my-tool`.
- Refused requests are printed where Quartzite is running, with the site that
  sent them or the name they asked for. Allowed requests are not.

## Examples

Create a note:

```bash
curl -X POST localhost:5003/api/docs -H 'Content-Type: application/json' \
  -d '{"title":"Rendering Notes","format":"md","content":"See [[Welcome]]."}'
```

Create a multi-file bundle:

```bash
curl -X POST localhost:5003/api/docs -H 'Content-Type: application/json' \
  -d '{"title":"Voxel Planet","files":{
        "index.html":"<canvas id=c></canvas><script src=\"sim.js\"></script>",
        "sim.js":"// served at /d/{id}/sim.js"}}'
```

Update one file in a bundle:

```bash
curl -X PUT localhost:5003/api/docs/<id> -H 'Content-Type: application/json' \
  -d '{"file":"sim.js","content":"// new version"}'
```

Retitle, rewriting every `[[Rendering Notes]]` that points at it:

```bash
curl -X PATCH localhost:5003/api/docs/<id> -H 'Content-Type: application/json' \
  -d '{"title":"Rendering"}'
```

Watch changes live:

```bash
curl -N localhost:5003/api/events
```

## Viewers and bundles

Documents run in a sandboxed iframe with no same-origin access, so they cannot
call the API. They talk to the shell with `postMessage`.

A viewer at `viewers/<format>.html` renders every document of that format:

```js
addEventListener('message', (e) => {
  if (e.data.type !== 'quartzite:doc') return
  render(e.data.content)          // e.data.doc, e.data.links also provided
})
parent.postMessage({ type: 'quartzite:ready' }, '*')
```

| message | direction | what it does |
|---|---|---|
| `quartzite:ready` | document → shell | ask for the target document |
| `quartzite:doc` | shell → viewer | `{doc, content, links}` |
| `quartzite:theme` | shell → document | `{name, tokens}` — the current palette, sent on load and on every theme change |
| `quartzite:navigate` | document → shell | `{id, at?}` — open another document; `at` (a spot inside it) becomes the route `#/doc/<id>?at=…` and reaches the document as its URL `#fragment` |
| `quartzite:save` | document → shell | `{reqId, file, content}` — rewrite a file in the document's *own* bundle (store only, ≤ 256 KB, no `..` or absolute paths) |
| `quartzite:save:result` | shell → document | `{reqId, ok}` or `{reqId, error}` |
