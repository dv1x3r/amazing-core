# Source reference

## pkg.go.dev

Amazing Core keeps its detailed handler, message, and GSF object reference in Godoc comments.

[**Message handlers**](https://pkg.go.dev/github.com/dv1x3r/amazing-core/internal/game#Handler)
document `internal/game`: when the client calls a handler and what the server does.

[**Game services**](https://pkg.go.dev/github.com/dv1x3r/amazing-core/internal/game/services#Service)
document `internal/game/services`: the game logic and the database access of the handlers.

[**Admin API services**](https://pkg.go.dev/github.com/dv1x3r/amazing-core/internal/api/services#Service)
document `internal/api/services`: the data of the dashboard pages, the asset import and the blob tools.

[**Message payloads**](https://pkg.go.dev/github.com/dv1x3r/amazing-core/internal/network/gsf/messages#pkg-types)
document `internal/network/gsf/messages`: the requests of the client and the responses.

[**Notify payloads**](https://pkg.go.dev/github.com/dv1x3r/amazing-core/internal/network/gsf/notify#pkg-types)
document `internal/network/gsf/notify`: the messages without a response, such as movement and chat.

[**GSF object types**](https://pkg.go.dev/github.com/dv1x3r/amazing-core/internal/network/gsf/types#pkg-types)
document `internal/network/gsf/types`: the objects inside the messages, such as players, items, zones and OIDs, and the enums.

## Unreleased versions

Public pkg.go.dev can show an exact unreleased commit only through a Go pseudo-version.

Resolve a branch to a pseudo-version with:

```sh
go list -m github.com/dv1x3r/amazing-core@dev
```

Then open:

```text
https://pkg.go.dev/github.com/dv1x3r/amazing-core@<pseudo-version>
```
