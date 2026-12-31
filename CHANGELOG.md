# Fablarr for Silo changes

These numbers identify plugin builds in the manifest.

## 0.2.6

- Check decoded JSON for echoed request keys and keep server error details out of Library Card and connection checks.

## 0.2.5

- Stop an echoed request key from reaching Library Card, the connection check or logs. Connection failures now avoid repeating private details from the upstream server.
- Clarify first sign-in and the request API’s lookup limits.
- [Upgrade manually](docs/setup.md#update-it) with the build for your Silo server. If you suspect a key was exposed, [replace it](docs/setup.md#change-the-key) in Fablarr and Silo.

## 0.2.4

- Show a book’s position in its series in search results.

## 0.2.3

- Add a Linux build for Intel and AMD alongside the ARM build, automatic checks and security guidance.
