# Data and databases

The `data/` directory contains `.sql` database migrations.

## SQLite Databases

For simplicity and portability, the project uses SQLite.
The `data/sql/` directory is embedded into the server binary at compile time, and migrations are run automatically at startup.

### core.db

**Schema:** `data/sql/core_db/`

The main SQLite database. Contains the assets, containers, items, zones, NPCs, quests, and players.

Managed by `goose` using migrations in `data/sql/core_db/updates/`. Shortcuts for creating, applying, and resetting migrations are available in the `Makefile`.

An initial squashed migration (`data/sql/core_db/base.sql`) includes both schema and seed data.

Use `data/sql/core_db/squash.sh` to squash update migrations into `base.sql`.
It is applied only to a new database, so an existing `core.db` has to be deleted after a squash.

Files under `data/sql/queries/` are named example SQL queries available to the admin dashboard's SQL Explorer.

### blob.db

**Schema:** `data/sql/blob_db/`

A separate SQLite database storing the **raw binary content** of game asset files.

Downloaded on startup if `storage.blob.download` is `true` and the database is missing.

When a client requests `/cdn/get/{cdnid}`, the server fetches the `blob` column for that `cdnid`.
It loads the whole file (up to 116 MB) into memory for every request.

For a public server, serve the files with a static web server such as nginx instead:
use **Extract files** on the **Asset Files** page, publish the folder,
and set its URL as `settings.assetDeliveryURL` in `config.json`.
The URL must end with `get/`, the Unity 3 client can not read its cached files without it.

The database can be populated on the **Asset Files** page of the admin dashboard.
