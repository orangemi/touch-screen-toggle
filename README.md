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

## Device behavior

The app only matches an HID-class device whose name exactly matches
`符合 HID 标准的触摸屏`. It does not match touchpads by partial name. If a
toggle requires administrator permission, Windows prompts for UAC for that
operation. The app reads status when it opens and refreshes it after an
operation.
