# Contributing to Fablarr for Silo

Use [private reporting](SECURITY.md#report-a-problem) for security concerns. For other bugs, include the Silo, Fablarr and plugin versions, the browser and steps to reproduce. Remove request keys, names, addresses and personal reading history.

## Build and test

With Docker running, run `./build.sh` from the project root. The build runs Go vet and tests, then writes both Linux binaries to `dist/`. It may need network access to fetch the build image and Go modules. The tests use a pretend Fablarr server.

- Add regression cases in [main_test.go](main_test.go). Use dummy keys and simulated responses.
- Keep the [request API](API.md) compatible. Use the signed-in Silo profile for identity and permissions. Check that switching profiles invalidates stale requests.
- Keep credentials out of the browser, errors and logs. Refuse redirects. Render book details as text.
- For Library Card changes, check phone and desktop widths, keyboard navigation and profile switching. Describe what you tested and update the [user guide](docs/using.md).

## Automatic checks

On pull requests and pushes to `main`, GitHub runs [the build and tests](.github/workflows/test.yml) and [security checks](.github/workflows/security.yml). Gitleaks scans Git history for secrets. Govulncheck checks Go code and dependencies for known vulnerabilities. Both scans also run weekly. [Dependabot](.github/dependabot.yml) checks GitHub Actions, Docker and Go modules monthly.

## CodeRabbit reviews

Automatic CodeRabbit reviews are paused on this repository until it reaches 10 stars. The maintainer plans to re-enable them through a pull request. You can still request a manual review by commenting `@coderabbitai review` on your pull request.

## Making a release

1. Put the new version in `manifest.json`, and its changes in [CHANGELOG.md](CHANGELOG.md) under a heading such as `## 1.2.3`. Say first if it needs a newer Fablarr.
2. To practise, run the [release workflow](.github/workflows/release.yml) by hand on GitHub. It does everything except publish.
3. Once that's on `main` and passes, push the tag `v1.2.3`. GitHub checks and builds it, then makes the release page with both files and `catalog.json`, which Silo servers read.

If you upload your own changed build to Silo, give it a higher version in `manifest.json` too. Keep the built files out of the repository.
