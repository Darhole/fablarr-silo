# Fablarr for Silo changes

## Unreleased

### Library Card

- Search results show a book’s position in its series when known.
- Connection checks and Library Card reject replies that repeat the request key. Server failures show a generic message to readers.

### Installation and maintenance

- [Choose a Linux build](docs/setup.md#3-build-the-plugin) for 64-bit Intel, AMD or ARM. [Upload updates manually](docs/setup.md#update-it).
- GitHub runs tests, looks for leaked secrets and checks for known Go vulnerabilities. Dependabot checks for dependency updates.
