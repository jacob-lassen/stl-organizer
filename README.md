# STL Organizer

A local Windows app that lives on an external drive and makes printable models easy to find by theme. It is a single `.exe` that opens as a page in your browser. There is nothing to install and no account.

- **Browse**: a picture gallery of all your kits, with a search box and tags to narrow it down. Open a kit to see all its pictures, edit it or open its folder.
- **Inbox**: name, tag and approve new zips and folders. The app unpacks them to the right place in the library.
- **Tags**: see how many kits each tag has, and add or remove loose tags.

## Download

[Download stl-organizer.exe](https://github.com/jacob-lassen/stl-organizer/releases/latest/download/stl-organizer.exe) (the newest version, for 64-bit Windows). Older versions are on the [releases page](https://github.com/jacob-lassen/stl-organizer/releases).

The `.exe` isn't signed, so Windows may say "Windows protected your PC" the first time. Click **More info**, then **Run anyway**.

## Using it

1. Put `stl-organizer.exe` in a folder on the drive and run it. Your browser opens <http://127.0.0.1:8750>. Close the console window to stop the app.
2. Drop a zip or folder in `_inbox`. It shows up on the Inbox page.
3. Fill in at least a producer and a name, and approve.

Nothing is unpacked or moved before you approve. If the kit already exists, the files are added to it, for example when the supported and unsupported files come in separate zips. A zip that is already in a kit can't be approved again.

RAR files are not supported. Unpack them yourself and drop the folder in `_inbox`.

To update the app, stop it and replace the `.exe`.

## Files on the drive

The app creates these folders next to the `.exe`:

| Folder | Contents |
|---|---|
| `_inbox` | New zips and folders, waiting to be approved |
| `_ingested` | The original zips and folders, after they are approved |
| `library` | The kits, in `producer/collection/name` |
| `_data` | The tag list (`tags.json`) and the search index (`index.db`) |

Each kit has a `kit.json` in its folder with its name, producer, collection and tags. The search index is rebuilt from those files every time the app starts, so restart it after changing a kit's files by hand.

## Fixing things by hand

Some things have no button in the app:

| Situation | Fix |
|---|---|
| A kit shouldn't be there | Delete its folder, restart the app, then move the zip from `_ingested` back to `_inbox` if you want to ingest it again |
| Files were added to the wrong kit | Delete those files, remove the zip from `ingested` in `kit.json`, and restart |
| You want another picture on the card | Put the picture in the kit's folder, set `thumbnail` in `kit.json` to its file name, and restart |
| A tag is in the wrong group | Edit `_data/tags.json` and restart |

## Development

The backend is Go, the page is Svelte, and the search index is SQLite. You only need Docker to build and test:

```sh
docker build --output . .       # builds stl-organizer.exe into the current folder
docker build --target test .    # runs the Go tests
```

If you build in WSL, put the `.exe` in a folder on the Windows side and run it there. SQLite's file locks don't work over `\\wsl.localhost`. For example:

```sh
docker build --output /mnt/c/Users/<you>/stl-organizer .
```

To release a new version, push a version tag. GitHub Actions runs the tests, builds the `.exe` and publishes it:

```sh
git tag v0.1.0 && git push origin v0.1.0
```

| Path | Contents |
|---|---|
| `cmd/stl-organizer` | Starts the server and opens the browser |
| `internal/web` | HTTP endpoints, and the tests |
| `internal/domain` | Business logic: `ingest`, `kits` and `tags` |
| `internal/adapters` | General tools for files and SQLite |
| `frontend` | The Svelte page, built into the `.exe` |

[GLOSSARY.md](GLOSSARY.md) explains the terms used in the app and the code, and [docs/adr](docs/adr) has the reasons behind the main choices.
