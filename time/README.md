# Time (045–048)

Work with Go's `time` package: tickers, reference-time formatting (`time.TimeOnly`, `time.DateTime`, `time.RFC3339`), duration arithmetic, and timestamp comparisons.

> **Go 1.23–1.27 Note:** Timer and ticker channels are now always synchronous (unbuffered) and garbage-collected promptly once unreferenced (`asynctimerchan` was permanently removed in Go 1.27).

- [045 — Tickers](045/README.md)
- [046 — Time Basics and Formatting](046/README.md)
- [047 — Time Arithmetic](047/README.md)
- [048 — Time Comparison and Operations](048/README.md)
