# kit.json is the real data

Each kit's name, producer, collection, tags, thumbnail and the hashes of the zips it came from live in a `kit.json` in its folder, and the tag list lives in `_data/tags.json`. SQLite is only a search index, rebuilt from those files at every startup, so tags follow a kit's folder when it is moved and losing the database loses nothing. Anything that must survive a restart therefore has to be in a file, not only in SQLite. Rebuilding every time is the simple starting point; optimize it only if startup turns out to be too slow.

## Considered Options

- **SQLite only**: simplest code, but a folder on its own knows nothing about its tags, and losing the database loses them all.
- **`kit.json` only, no database**: one place to write, but search would have to be done in memory.
- **Producer, collection and name taken from the folder path**: rejected because dragging a folder in Explorer would change the kit's data, and names would be limited to what Windows allows in folder names.
