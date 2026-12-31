# Fablarr for Silo

A Silo plugin that lets people ask for audiobooks and ebooks. It adds a page called Library Card, where they search for a book, ask for it and see how far it's come. [Fablarr](https://github.com/Darhole/fablarr) keeps the requests, the limits and who may ask, and finds the books.

![Library Card](docs/images/library-card.png)

- [Set it up](docs/setup.md)
- [Use Library Card](docs/using.md), a page to share with the people who'll use it
- [The request API](API.md), for connecting other apps to Fablarr

## Before you install it

- The page works in Silo's web app, including on a phone's browser. Silo's own phone and TV apps don't show plugin pages.
- It needs a Fablarr with the request API. Until that's merged, it's on Fablarr's `requests` branch.
- It was tested with Silo 0.24.0, and is built for Silo's Linux arm64 container.

## Safety

- Silo tells the plugin who is signed in, so the page can't ask as someone else.
- The request key stays in Silo's plugin settings. The page never gets it, and it isn't logged. Keep it private: anyone with it can ask for books as an admin, or see and withdraw other people's requests. It doesn't open Fablarr's own page.
- The plugin only talks to Fablarr. Covers load in the person's browser from the book sites Fablarr uses.
- Book details are shown as text, never as code.

Silo runs plugins with its own access, as it does every plugin, so only install a build you trust.

## The code

`./build.sh` runs the tests in Docker and saves the plugin as `dist/fablarr-for-silo`.

| File | What it does |
|---|---|
| `main.go` | Answers the page and passes requests on to Fablarr |
| `internal/fablarr/client.go` | Talks to Fablarr |
| `page/` | Library Card itself |
| `manifest.json` | The plugin's name, page addresses and settings |
| `main_test.go` | The tests, against a pretend Fablarr |
