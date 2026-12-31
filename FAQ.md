# Fablarr for Silo FAQ

## Where is Library Card?

Open Silo in a web browser on your phone or computer and look under **Apps** in the sidebar. Silo’s native phone and TV apps do not show plugin pages. If the link is missing in the browser, ask the server admin to check that the plugin is enabled.

## Do I need Fablarr’s password?

No. Sign in to Silo and choose your own profile. Only the server's admin sets up the plugin, with a private request key that nobody else needs.

## Why does my request say “Looking for it”?

The book is on the wanted list. The server owner controls when Fablarr searches and which sites it can use. With automatic search off, requesting a book does not start a search. See [request statuses](docs/using.md#see-how-its-going).

## Does following a book use my allowance?

Following a book already on the wanted list costs nothing. Asking for both formats of a new book uses two places. Each profile has its own [request limit](docs/using.md#your-limit).

## Why did the page ask me to reload?

Another tab may have changed the active Silo profile. Check who is signed in before reloading. If you see a message about too many lookups, wait a minute and try again.

## Who sees my requests?

The server owner sees your name and book choices. If the owner enables Discord posts, people in that channel can see them too. The decline reason stays out of Discord.

## Which build should I upload?

The one for your Silo server's processor, whatever device you open Library Card on. [Adding the repository](docs/setup.md#3-install-it-in-silo) picks it for you.

## Do I lose requests when I update or remove the plugin?

No. Requests stay in Fablarr. See [Update it](docs/setup.md#update-it).
