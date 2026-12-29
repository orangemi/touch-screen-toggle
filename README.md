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

The app identifies the touchscreen independently of the Windows display
language. It matches an `HIDClass` device whose hardware IDs contain the HID
top-level collection usage `HID_DEVICE_UP:000D_U:0004` (Usage Page `0x000D`
Digitizers, Usage `0x0004` Touch Screen), including vendor-prefixed IDs such
as `HID\VID_2808&UP:000D_U:0004`. Touchpads are not matched: precision
touchpads use `HID_DEVICE_UP:000D_U:0005`, mice use `HID_DEVICE_SYSTEM_MOUSE`,
and names containing `touchpad`, `touch pad`, `触摸板`, or `触控板` are
excluded defensively.

If automatic matching fails or finds multiple touchscreens, set the
`TOUCHSCREEN_TOGGLE_INSTANCE_ID` environment variable to an exact device
instance ID (for example
`HID\VEN_8086&DEV_E448&SUBSYS_24241D72&REV_01&COL01\4&199C1487&0&0000`) to
select the device explicitly. The elevated helper receives the same override.
When no device matches, the app shows "找不到设备"; when multiple candidates
exist, the error lists their instance IDs.

If a toggle requires administrator permission, Windows prompts for UAC for
that operation. The app reads status when it opens and refreshes it after an
operation.
