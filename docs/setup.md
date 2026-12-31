# Set it up

You need admin access to Silo and Fablarr, and Docker to build the plugin with.

## 1. Get Fablarr ready

Finish Fablarr’s first sign-in with the setup code in its container log if needed. Follow [Let people ask for books in Silo](https://github.com/Darhole/fablarr/blob/main/docs/setup.md#let-people-ask-for-books-in-silo) in Fablarr's setup guide. It puts Fablarr on a network Silo can reach and shows where to make the request key.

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

This leaves two files in `dist`. Use `fablarr-for-silo-amd64` if Silo runs on an Intel or AMD computer, and `fablarr-for-silo-arm64` on an Apple silicon Mac, a Raspberry Pi or another ARM computer.

## 4. Install it in Silo

1. In Silo, open Admin > Plugins > Catalog. At the bottom, choose the file for your computer and press **Upload**. Silo marks it as unverified, because it isn't from Silo's own catalog.
2. Enter Fablarr's address as Silo reaches it, usually `http://fablarr:8787`, and the request key. That isn't Fablarr's password.
3. Press **Check connection**, then save.

Library Card then appears in the sidebar under Apps. Silo doesn't need a restart.

## Update it

Uploaded plugins need a manual update. A newer release already has its version set. Leave `manifest.json` unchanged.

1. Get the newer source and [build it](#3-build-the-plugin). If you already have the new build for your server, skip this step.
2. Open **Admin > Plugins > Catalog** and upload the file for your server’s processor.
3. Check the saved address and run **Check connection**. Open Library Card to confirm your requests appear.

If you maintain a modified build, see [Preparing a plugin update](../CONTRIBUTING.md#preparing-a-plugin-update).

## Change the key

In Fablarr, open Settings > Requests from other people and press **Make a new key**. The old one stops working at once, so Library Card can't reach Fablarr until you enter the new one in the plugin's settings.

## Remove it

Uninstall it in Silo under Admin > Plugins. Requests and wanted books stay in Fablarr. To stop other apps asking altogether, press **Turn off** next to the key in Fablarr's Settings.

## If something's wrong

| What you see | What to check |
|---|---|
| "Fablarr didn't accept the request key" | The key in Silo is the one Fablarr shows in Settings > Requests from other people |
| "The address should look like http://fablarr:8787" | It's a full address that starts with `http://` or `https://` |
| "Fablarr isn't answering right now" | Fablarr is running, on a network Silo is on, and has `ALLOWED_HOSTS: fablarr` |
| "Library Card isn't set up yet" | The address and key are saved in the plugin's settings |
| No link in the sidebar | The plugin is turned on, and you're in Silo's web app |
