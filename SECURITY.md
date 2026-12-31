# Security

## Report a problem

Please don't open a public issue. Use [Report a vulnerability](https://github.com/Darhole/fablarr-silo/security/advisories/new) instead. Say what you did, what happened, and your versions of the plugin, Fablarr and Silo. Leave out your own passwords and keys.

If the problem is in Silo itself, report it to [Silo](https://github.com/Silo-Server/silo-server). This is a hobby project, so there's no promised response time. Only the latest version gets fixes.

## Run it safely

- **Only install a build you trust.** Silo runs plugins with its own access.
- **Keep Fablarr off the internet.** Only the Silo server has to reach it. Put both on the same Docker network, or on your home network.
- **Treat the request key like a password.** Anyone with it who can reach Fablarr can ask for books as an admin, and see or withdraw anyone's requests. If it gets out, [replace it in Fablarr and every connected app](docs/setup.md#change-the-key).
- **Decide who may ask.** At first, everyone with a Silo account may. If Fablarr's automatic search is on, a request can lead to a download without you seeing it first. Turn on **Ask me before adding a book** in Fablarr to review requests for new books from regular users. Silo admins bypass approval and request limits.
- **Check the address before testing or saving.** The plugin sends the request key to that address. Use a private Docker network or HTTPS and keep Silo settings and backups private.
- **Protect reading history.** Review Discord sharing before inviting readers. Anyone in the channel can see names and titles. Use separate Fablarr instances for unrelated Silo servers because account and profile IDs may overlap.
