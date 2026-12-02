# Concurrency (032–044)

Explore Go's signature concurrency primitives: goroutines, unbuffered and buffered channels, directional channels, `select`, timeouts, channel closing, and `sync.WaitGroup.Go` (Go 1.25+).

> **Go 1.25–1.27 Concurrency Tooling:**
> - Use `sync.WaitGroup.Go` to spawn and track goroutines without manual `Add`/`Done` boilerplate.
> - Use `testing/synctest` (Go 1.25+, with `synctest.Sleep` in Go 1.27) to deterministically test concurrent, time-dependent code.
> - Use Go 1.27's new **`goroutineleak`** profile (`runtime/pprof` / `/debug/pprof/goroutineleak`) to detect permanently blocked goroutines in production.

- [032 — Introduction to Goroutines](032/README.md)
- [033 — Basic Channels](033/README.md)
- [034 — Buffered Channels](034/README.md)
- [035 — Channel Synchronization](035/README.md)
- [036 — Sequential Execution with Channels](036/README.md)
- [037 — Receive-Only Channels](037/README.md)
- [038 — Send-Only Channels](038/README.md)
- [039 — Select with Multiple Channels](039/README.md)
- [040 — Channels and Timeouts](040/README.md)
- [041 — Closing Channels](041/README.md)
- [042 — Range Over Buffered Channels](042/README.md)
- [043 — Range Over Unbuffered Channels](043/README.md)
- [044 — Multiple Goroutines with WaitGroup.Go](044/README.md)
