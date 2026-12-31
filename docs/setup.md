# Set it up

You need to be an admin in Silo, and to have Fablarr running.

## 1. Get Fablarr ready

Finish Fablarr’s first sign-in with the setup code in its container log if needed. Follow [Let people ask for books in Silo](https://github.com/Darhole/fablarr/blob/main/docs/setup.md#let-people-ask-for-books-in-silo) in Fablarr's setup guide. It puts Fablarr on a network Silo can reach and shows where to make the request key.

If Fablarr and Silo are on different computers, skip the network and `ALLOWED_HOSTS` changes and only make the key. Fablarr's address is then `http://<its IP address>:8787`.

## 2. Decide who may ask

In Fablarr, open Settings > Requests.

At first, everyone may ask for 10 books every 7 days, and each request goes straight onto the wanted list. Each Silo profile has its own limit.

- To see requests first, tick **Ask me before adding a book**.
- To choose who may ask, untick **New people may ask for books**. Each person appears under **People** once they've opened Library Card, and you can allow them there.

Press **Save rules**. **New people may ask for books** only affects people who haven't opened Library Card yet. The limit and approval rules apply to everyone except admins, though a person's own **Limit** wins. Changes under **People** save by themselves. Clear a person's **Limit** to use the usual one. Silo admins have no limit and never need approval.

If Fablarr's automatic search is on, an accepted request can be found and downloaded without you seeing it first.

Tell readers if Fablarr [posts requests to Discord](https://github.com/Darhole/fablarr/blob/main/docs/setup.md#post-requests-to-discord). Channel members can see names and book choices.

## 3. Install it in Silo

1. In Silo, open **Admin > Integrations > Plugins**, choose the **Catalog** tab and find **Repositories**. Press **Add repository**.
2. Give it a name such as `Fablarr`, and enter the address below. If it asks for a source type, choose **Catalog index (JSON)**.

   ```
   https://github.com/Darhole/fablarr-silo/releases/latest/download/catalog.json
   ```

3. Find **Fablarr for Silo** in the catalog, press **Install** and confirm. Silo picks the build for your server's processor. It says the plugin is from an external source, because Silo's own team hasn't reviewed it.
4. Enter Fablarr's address as Silo reaches it, usually `http://fablarr:8787`, and the request key. That isn't Fablarr's password.
5. Press **Check Connection**, then save.

Library Card then appears in the sidebar under Apps. Open it in a browser with a profile selected. **My requests** should load.

### Or upload a file

Download the file for your Silo server's processor from the [releases page](https://github.com/Darhole/fablarr-silo/releases): `fablarr-for-silo-amd64` for Intel and AMD, or `fablarr-for-silo-arm64` for ARM. On the same **Catalog** tab, choose it under **Install from a file** and press **Upload**, then carry on from step 4. Silo marks an uploaded plugin as unverified and can't look for updates to it.

To switch from an uploaded file to the repository later, add the repository, uninstall the plugin and install it from the catalog. Then enter the address and request key again, as Silo forgets them. Requests aren't lost, because Fablarr keeps them.

You can also [build the file yourself](../CONTRIBUTING.md#build-and-test).

## Update it

If you added the repository, Silo checks for new versions every day and installs them. To decide yourself, open the plugin and set **Updates** to **Ask before updating**. **Check for updates** on the Plugins page checks right away. If you uploaded a file, upload the newer one the same way. Your address and key stay.

The [changes](../CHANGELOG.md) say what's new, and whether you need a newer Fablarr. Afterwards, open Library Card and check that your requests appear.

## Change the key

In Fablarr, open Settings > Requests and press **Make a new key**. The old one stops working at once, so Library Card can't reach Fablarr until you copy the new one into the plugin’s **Request key** field. Press **Check Connection** and **Save**. Update any other apps that used the old key.

## Remove it

Uninstall it in Silo under **Admin > Integrations > Plugins**. Requests and wanted books stay in Fablarr. To stop other apps asking altogether, press **Turn off** next to the key in Fablarr's Settings > Requests.

## If something's wrong

| What you see | What to check |
|---|---|
| "Fablarr didn't accept the request key" | The key in Silo is the one Fablarr shows in Settings > Requests |
| "The address should look like `http://fablarr:8787`" | It's a full address that starts with `http://` or `https://`. Leave out logins and `/api/requests/v1`. Use the final address because the plugin refuses redirects |
| "This address isn't allowed" | Add the hostname Silo uses to Fablarr’s `ALLOWED_HOSTS` and recreate the container |
| "Fablarr isn't answering right now" | Run **Check Connection**, and check the address and that both are on the same network. A slow or garbled reply shows this message too |
| "Library Card isn't set up yet" | The address and key are saved in the plugin's settings |
| No link in the sidebar | The plugin is turned on, and you're in Silo's web app |
