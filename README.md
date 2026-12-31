# Fablarr for Silo

A Silo plugin that lets people ask for audiobooks and ebooks. It adds a page called Library Card, where they search for a book, ask for it and see how far it's come. [Fablarr](https://github.com/Darhole/fablarr) keeps the requests, the limits and who may ask, and decides when to search for releases.

![Library Card](docs/images/library-card.png)

- [Set it up](docs/setup.md)
- [Use Library Card](docs/using.md), a page to share with the people who'll use it
- [The request API](API.md), for connecting other apps to Fablarr
- [Frequently asked questions](FAQ.md)
- [Changes and upgrade notes](CHANGELOG.md)
- [Contributing](CONTRIBUTING.md)

## Before you install it

- The page works in Silo's web app, including on a phone's browser. Silo's own phone and TV apps don't show plugin pages.
- Finish Fablarr’s first sign-in and make a request key under **Settings > Requests**. You can take requests while downloads are locked.
- It needs Silo on Linux, on an Intel, AMD or ARM processor. It's been used on a real server with Silo 0.24 on ARM. The Intel and AMD build has only been built and checked automatically.

## Safety

- The plugin uses Silo’s signed-in account and profile. After a profile switch, reload older tabs.
- The request key stays in Silo's plugin settings. Keep it private. A key holder can impersonate any profile, including an admin.
- The plugin sends book requests to Fablarr. Fablarr can share names and titles with a Discord channel. Covers load in the person's browser from the book sites Fablarr uses.
- Book details are shown as text, never as code.

Silo runs plugins with its own access, as it does every plugin, so only install a build you trust. [Security](SECURITY.md) has the precautions to take, and how to report a problem privately.

## The code

`./build.sh` runs the tests in Docker and saves the plugin in `dist`, for each kind of processor.

| File | What it does |
|---|---|
| `main.go` | Answers the page and passes requests on to Fablarr |
| `internal/fablarr/client.go` | Talks to Fablarr |
| `page/` | Library Card itself |
| `manifest.json` | The plugin's name, page addresses and settings |
| `main_test.go` | The tests, against a pretend Fablarr |
| `catalog.sh` | Makes the list Silo reads to install and update the plugin |

## What to expect

This is a hobby project, made for one home server. Most of the code was written by AI, with the owner deciding what it should do. AI models reviewed it too, and it has automatic tests. No professional has audited it, and there's no promise of help or fixes. The server's owner is responsible for what gets downloaded.

## License

Fablarr for Silo is free software under the [GNU AGPL](LICENSE), version 3 or later. You can use, change and share it. If you share a changed version, or let others use one over a network, you have to offer them its source code under the same license. It comes with no warranty.

It isn't an official Silo plugin, and isn't connected with Silo Media L.L.C. Silo is their trademark.
