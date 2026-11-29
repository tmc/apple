# ax-space-inspector

Combines [`x/axuiautomation`](../../../x/axuiautomation) and
[`x/skylight`](../../../x/skylight) to inspect the active macOS Space alongside
an application's Accessibility window list, reporting each window's `CGWindowID`,
title, screen frame, Space IDs, and off-space status.

## Usage

```sh
go run ./examples/ui/ax-space-inspector -app com.apple.finder
go run ./examples/ui/ax-space-inspector -app Safari -json
```

Or install as a prefixed binary:

```sh
go install ./examples/ui/ax-space-inspector
ax-space-inspector -app Finder
```

Grant Accessibility permission to your terminal in **System Settings → Privacy &
Security → Accessibility** to enumerate application windows.
