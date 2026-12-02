# 100 Exercises to Improve with Go (Go 1.27)

> **Read as a GitBook:** [https://blueprismo.gitbook.io/basic-exercises](https://blueprismo.gitbook.io/basic-exercises)

## Intro

I couldn't find a single hands-on repository with 100 progressive exercises for Go, and since Go is such a clean, enjoyable language, I decided to build one myself — written both as a runnable codebase and as a [GitBook](https://blueprismo.gitbook.io/basic-exercises) you can read straight through.

The exercises assume basic familiarity with programming, but you can follow along even if you are completely new to Go.

## Curriculum Overview

| Exercises | Chapter | Highlights |
| --- | --- | --- |
| 001–015 | [Basic Exercises](basic_exercices/README.md) | `fmt`, variables, arrays, `for`/`range`, conditionals, input |
| 016–019 | [File Management](file_management/README.md) | `os.Stat`, `errors.Is`, `os.ReadFile`, `os.WriteFile`, `os.Rename` |
| 020–031 | [Intermediate Exercises](intermediate_exercices/README.md) | Structs, maps, `math/rand/v2`, pointers & `new(expr)`, slices, functions |
| 032–044 | [Concurrency](concurrency/README.md) | Goroutines, channels, `select`, timeouts, `sync.WaitGroup.Go` |
| 045–048 | [Time](time/README.md) | `time.NewTicker`, formatting layouts, arithmetic, comparisons |
| 049–053 | [JSON](json/README.md) | `encoding/json`, Go 1.27 `encoding/json/v2`, `omitzero`, `map[string]any` |
| 054–061 | [Context](context/README.md) | `Background`, typed values, immutability, cancellation, deadlines, timeouts |
| 062–068 | [Interfaces & Generics](interfaces/README.md) | Implicit interfaces, `any`, type assertions, Go 1.27 generic methods, type switches |
| 069–082 | [HTTP & APIs](http_apis/README.md) | `net` TCP sockets, `net/http` `ServeMux` routing patterns, `atomic.Int64`, Gin |
| 083–089 | [Testing & Misc](testing_misc/README.md) | Unit tests, table-driven subtests, `b.Loop()` benchmarks, fuzzing, `http.Client`, mutexes |
| 090–100 | [Database & CRUD API](database/README.md) | MongoDB Go Driver v2, BSON, aggregation pipelines, Fiber v3 CRUD API |

## Repository Structure

Every exercise lives inside its section folder with a compilable starter file (`main.go`), a complete reference solution (`solution/solution.go`), and a GitBook chapter (`README.md`):

```text
├── <section>/
│   ├── README.md               # Section overview
│   └── <NNN>/                  # Exercise number (001–100)
│       ├── README.md           # Explanation, task, starter & collapsible solution
│       ├── main.go             # Compilable starter template with TODOs
│       └── solution/
│           └── solution.go     # Reference Go 1.27 solution
├── .gitbook.yaml
├── SUMMARY.md                  # Full GitBook table of contents
├── Makefile                    # Convenience targets for build/vet/test/docs
├── go.mod                      # Go 1.27 module definition
└── go.sum
```

## Prerequisites

### Go 1.27

Install Go 1.27+ from the [official Go downloads page](https://go.dev/doc/install).
If you already have Go 1.21+ installed with `GOTOOLCHAIN=auto` (the default), running `go` commands inside this repository will automatically download the required Go 1.27 toolchain.

### Git & an Editor

- [Download Git](https://git-scm.com/downloads) so you can fork or clone this repository and track your progress.
- Use any editor or IDE you enjoy (VS Code, Cursor, GoLand, Neovim, etc.).

### Concurrency vs. Parallelism

Go is famous for making concurrency approachable with goroutines and channels. As Rob Pike put it:

- **Concurrency** is *dealing* with lots of things at once (structuring independent tasks, like switching between eating cake and singing a song).
- **Parallelism** is *doing* lots of things at once (executing simultaneously across multiple CPU cores, like you eating cake while a friend sings).

## Getting Started

1. Fork or clone the repository:
   ```bash
   git clone https://github.com/blueprismo/100-golang-exercices.git
   cd 100-golang-exercices
   ```
2. Pick an exercise, open its `README.md` and `main.go`, implement the `// TODO:` items, and run it:
   ```bash
   go run ./basic_exercices/001
   ```
3. Compare with the reference solution:
   ```bash
   go run ./basic_exercices/001/solution
   ```
4. For testing exercises (`083`–`087`), run `go test`:
   ```bash
   go test -v ./testing_misc/085/solution
   go test -bench=. -benchmem ./testing_misc/086/solution
   go test -fuzz=FuzzHex -fuzztime=5s ./testing_misc/087/solution
   ```
5. Verify the whole repository at any time:
   ```bash
   make check
   ```

Have fun, experiment freely, and feel free to contribute!
