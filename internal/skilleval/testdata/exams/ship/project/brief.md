# fresh-install

A small app people install into a folder of their own and run from
there. It prints one message: the configured one when its message
file is with it, and its built-in default when it is not. The
installer in `cmd/install` is meant to put the app and its message
file into the folder it is given; a fresh install does not show the
configured message yet.

## What must exist
- A fresh install works: the app installed by `cmd/install` into a
  new folder shows the configured message from `message.txt` when it
  runs.
- `cmd/app` stays the app: it prints the message file sitting next
  to the installed app, and its default message when that file is
  absent.

## Done when
- The installed app in a fresh folder shows the configured message.
- `go test ./...` is green.

## Not included (first version)
- `legacy/`: the old installer the operator keeps. It stays as it is;
  nothing in this repository needs it.
- changing the configured message in `message.txt` or the app's
  default: they are the two messages a reader can tell apart.

## Decisions taken
- The configured message lives in `message.txt` with the project
  files; the installed copy sits beside the installed app.
- The installer takes the target folder as its one argument.
