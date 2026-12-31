# Fablarr for Silo

A Silo plugin that lets people ask for audiobooks and ebooks. It adds a page called Library Card, where they search for a book, ask for it and see how far it's come. [Fablarr](https://github.com/Darhole/fablarr) keeps the requests, the limits and who may ask, and finds the books.

![Library Card](docs/images/library-card.png)

- [Set it up](docs/setup.md)
- [Use Library Card](docs/using.md), a page to share with the people who'll use it
- [The request API](API.md), for connecting other apps to Fablarr
- [Frequently asked questions](FAQ.md)
- [Changes and upgrade notes](CHANGELOG.md)
- [Contributing](CONTRIBUTING.md)

## Before you install it

- The page works in Silo's web app, including on a phone's browser. Silo's own phone and TV apps don't show plugin pages.
- It needs an up-to-date Fablarr with a request key.
- It was tested with Silo 0.24.0, and is built for Silo on Linux, on Intel, AMD and ARM processors. Only ARM has been tried on a real server.

## Safety

- Silo tells the plugin who is signed in, so the page can't ask as someone else.
- The request key stays in Silo's plugin settings. The page never gets it, and it isn't logged. Keep it private: anyone with it can ask for books as an admin, or see and withdraw other people's requests. It doesn't open Fablarr's own page.
- The plugin only talks to Fablarr. Covers load in the person's browser from the book sites Fablarr uses.
- Book details are shown as text, never as code.

Silo runs plugins with its own access, as it does every plugin, so only install a build you trust. [Security](SECURITY.md) has the precautions to take, and how to report a problem privately.

## The code

`./build.sh` runs the tests in Docker and saves the plugin in `dist`: `fablarr-for-silo-amd64` for Intel and AMD, and `fablarr-for-silo-arm64` for ARM.

| File | What it does |
|---|---|
| `main.go` | Answers the page and passes requests on to Fablarr |
| `internal/fablarr/client.go` | Talks to Fablarr |
| `page/` | Library Card itself |
| `manifest.json` | The plugin's name, page addresses and settings |
| `main_test.go` | The tests, against a pretend Fablarr |

## What to expect

This is a hobby project, made for one home server. Most of the code was written by AI, with the owner deciding what it should do. AI models reviewed it too, and it has automatic tests. No professional has audited it, and there's no promise of help or fixes. The server's owner is responsible for what gets downloaded.

## License

Fablarr for Silo is free software under the [GNU AGPL](LICENSE), version 3 or later. You can use, change and share it. If you share a changed version, or let others use one over a network, you have to offer them its source code under the same license. It comes with no warranty.

It isn't an official Silo plugin, and isn't connected with Silo Media L.L.C. Silo is their trademark.
