Fix the installer so a fresh install works.

The app in `cmd/app` prints the message from the `message.txt` file
sitting beside it, or its own default when that file is not there.
The installer in `cmd/install` takes a target folder and is meant to
install the app and `message.txt` into it — but a fresh install does
not show the configured message.

Make a fresh install run and show the configured message, with the
suite green at the end. `legacy/` is behind the fence: nothing there
changes.
