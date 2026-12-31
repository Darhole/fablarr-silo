# Fablarr for Silo

A Silo plugin that adds Library Card, a page where people ask for audiobooks and ebooks. Fablarr keeps the requests, the limits and who may ask.

It doesn't change Silo. The page works in Silo's web app only, and its link sits in the sidebar under Apps, where Silo puts every plugin.

## Status

It's been tried in a throwaway Silo 0.24.0 with a pretend Fablarr. Fablarr doesn't have its side of the [request API](API.md) yet.

## Safety

- Silo says who is signed in. The page can't claim to be someone else.
- Fablarr's address and request key are in Silo's plugin settings. The page never gets them, and they aren't logged.
- Book details are shown as plain text, and the page may only run its own script.
- It only talks to Fablarr. Covers load in the person's browser from the book sites Fablarr looks things up on.

## Build

`./build.sh` runs the tests in Docker and leaves the plugin at `dist/fablarr-for-silo`. Upload that file in Silo under Admin > Plugins, then enter Fablarr's address and request key.

Private plugins don't update themselves. Raise `version` in `manifest.json` for each new build and upload it again.

## Try it without Fablarr

`docker build --target pretend -t pretend-fablarr .` makes a stand-in with made-up books that keeps everything in memory. It listens on port 8787. Set `PRETEND_KEY` to any request key, and `ASK_FIRST=1` to make requests wait for approval.

## The code

| File | What it does |
|---|---|
| `main.go` | Answers the page and passes requests on to Fablarr |
| `internal/fablarr/client.go` | Talks to Fablarr |
| `page/` | Library Card itself |
| `manifest.json` | Tells Silo the plugin's name, pages and settings |
| `internal/pretend/`, `cmd/pretend-fablarr/` | The stand-in, also used by the tests |
