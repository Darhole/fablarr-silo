# Set it up

You need admin access to Silo and Fablarr, a Silo running its Linux arm64 container, and Docker at `/usr/local/bin/docker`, where the build script looks for it.

## 1. Get Fablarr ready

Follow [Let people ask for books in Silo](https://github.com/Darhole/fablarr/blob/main/docs/setup.md#let-people-ask-for-books-in-silo) in Fablarr's setup guide. It makes the request key and puts Fablarr on a network Silo can reach.

## 2. Decide who may ask

In Fablarr, open Settings > Requests from other people.

At first, everyone may ask for 10 books every 7 days, and each request goes straight onto the wanted list. Each Silo profile has its own limit.

- To see requests first, tick **Ask me before adding a book**.
- To choose who may ask, untick **New people may ask for books**. People show up here once they've opened Library Card, and you can then allow each one.

Press **Save changes**. Silo admins have no limit and never need approval.

If Fablarr's automatic search is on, an accepted request can be found and downloaded without you seeing it first.

## 3. Build the plugin

In a terminal, in the folder with the plugin's code:

```sh
./build.sh
```

This leaves the plugin at `dist/fablarr-for-silo`.

## 4. Install it in Silo

1. In Silo, open Admin > Plugins > Catalog. At the bottom, choose `dist/fablarr-for-silo` and press **Upload**. Silo marks it as unverified, because it isn't from Silo's own catalog.
2. Enter Fablarr's address as Silo reaches it, usually `http://fablarr:8787`, and the request key. That isn't Fablarr's password.
3. Press **Check connection**, then save.

Library Card then appears in the sidebar under Apps. Silo doesn't need a restart.

## Update it

Raise `version` in `manifest.json`, build it and upload it again. Plugins you upload yourself don't update on their own.

## Change the key

Save a new key in Fablarr's `secrets/request_key`, run `docker compose up -d --force-recreate` there, then enter it in the plugin's settings. Library Card can't reach Fablarr until both match.

## Remove it

Uninstall it in Silo under Admin > Plugins. Requests and wanted books stay in Fablarr. To stop other apps asking altogether, take `REQUEST_KEY_FILE` out of Fablarr's `compose.yml` and run `docker compose up -d` there.

## If something's wrong

| What you see | What to check |
|---|---|
| "Fablarr didn't accept the request key" | The key in Silo is the one in Fablarr's `secrets/request_key`, and Fablarr was restarted after it was made |
| "The address should look like http://fablarr:8787" | It's a full address that starts with `http://` or `https://` |
| "Fablarr isn't answering right now" | Fablarr is running, on a network Silo is on, and has `ALLOWED_HOSTS: fablarr` |
| "Library Card isn't set up yet" | The address and key are saved in the plugin's settings |
| No link in the sidebar | The plugin is turned on, and you're in Silo's web app |
