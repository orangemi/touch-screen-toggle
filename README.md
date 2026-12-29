# Touchscreen Toggle

A small Windows app for checking and toggling the built-in touchscreen through
Windows device management APIs.

## Build

Requires Go 1.27.3 or newer. The MyGo CLI is pinned in `go.mod`.

```sh
go test ./...
go tool mygo build -platform windows/amd64 -skip-installer
```

The standalone executable is written to
`build/windows-amd64/Touchscreen Toggle.exe`. Run it on Windows 10 or 11
(x64); no installer is required.

## Publish a release

After the workflow file is merged into the default branch, open
**Actions → Release Windows EXE → Run workflow**, select any branch to
release, and leave the version as `auto` or enter a SemVer override such as
`0.1.0`. Auto uses the nearest reachable stable `vX.Y.Z` tag:

- on the tag: `v0.1.0`
- after the tag: `v0.1.0-3-gabcdef12`
- when no stable version tag is reachable: the 8-character commit hash

Auto-generated `-<count>-g<hash>` tags are excluded from future version
bases, so the suffix does not grow recursively. The workflow creates the
release tag at the selected branch's commit and publishes the versioned
Windows x64 executable plus its SHA-256 checksum. All runs create regular
GitHub Releases, including auto versions with a `-count-ghash` suffix. The
release version overrides `mygo.json` at build time.

The workflow is manual-only. GitHub permits users with write access to this
repository to run it; manage that access through the repository's collaborator
settings.

There are currently no release tags. Use the override `v0.1.0` for the first
stable release to establish the version base; subsequent releases can use
`auto`. For a later intentional stable version, override with a new
`MAJOR.MINOR.PATCH`, such as `0.2.0`.

## Device behavior

The app only matches an HID-class device whose name exactly matches
`符合 HID 标准的触摸屏`. It does not match touchpads by partial name. If a
toggle requires administrator permission, Windows prompts for UAC for that
operation. The app reads status when it opens and refreshes it after an
operation.
