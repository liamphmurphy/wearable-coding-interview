# Go Coding Exercise

Welcome, and thanks for taking the time to interview with us!

This is a live, 45-minute session, intros included. You'll build a small piece of a realistic
backend service in Go while sharing your screen, and then we'll talk through what
you built. It's meant to feel like a normal working session, not a puzzle.

## Installing Go

You'll need **Go 1.22 or newer**. Run `go version` to check. If you don't have it,
here's the quickest route for each OS:

| OS      | Command                                           |
|---------|---------------------------------------------------|
| macOS   | `brew install go` (with [Homebrew](https://brew.sh)) |
| Windows | `winget install GoLang.Go` (then open a new terminal) |
| Linux   | The `curl` commands below (any distro)            |

**Linux.** This downloads the latest official release for your CPU
(x86-64 or ARM64) into `/usr/local/go` and adds it to your `PATH`. If Go is
already installed there, it's moved aside to `/usr/local/go.bak-<timestamp>`
first, so nothing is deleted:

```sh
GO_VERSION=$(curl -fsSL 'https://go.dev/VERSION?m=text' | head -1)
ARCH=$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/')
if [ -d /usr/local/go ]; then sudo mv /usr/local/go "/usr/local/go.bak-$(date +%Y%m%d%H%M%S)"; fi
curl -fsSL "https://go.dev/dl/${GO_VERSION}.linux-${ARCH}.tar.gz" | sudo tar -C /usr/local -xz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.profile
export PATH=$PATH:/usr/local/go/bin
go version
```

Avoid `apt install golang-go` and similar distro packages. They're often older
than 1.22.

If none of these work for you, download the installer for your OS from
[go.dev/dl](https://go.dev/dl/) and follow [go.dev/doc/install](https://go.dev/doc/install).

## Before the session

- Install Go (see above) and confirm `go version` reports 1.22 or newer.
- Set up the editor, terminal and AI tools you normally work with, and make sure
  they're working.
- Clone this repo and confirm the starter code builds:

  ```sh
  cd pulse
  go build ./...
  ```

  `go test ./...` will **fail** on a fresh clone. That's expected: the starter
  test exercises code you'll write during the session.

You don't need to read ahead or prepare anything else. We'll go through the
problem together at the start.

## How the session runs

| Time      | What happens                                                    |
|-----------|-----------------------------------------------------------------|
| ~10 min   | Intros and a quick chat                                         |
| ~5 min    | Read the problem in [`pulse/README.md`](pulse/README.md), ask questions |
| ~20 min   | Build it, thinking out loud as you go                           |
| ~10 min   | Walk us through your code and decisions, plus a few what-if questions |

## Ground rules

- **Use whatever tools you normally would,** including AI assistants, docs and
  search. We care about whether you understand and can stand behind what you
  ship, not whether you typed every line yourself.
- **Think out loud.** We're more interested in how you reason about trade-offs
  than in a finished solution. Unfinished but well-reasoned is a good outcome.
- **Ask questions.** If something is unclear, ask, as you would with a teammate.
  Some things are deliberately left for you to decide. When that happens, make a
  reasonable call and tell us why.
- **Standard library only,** please. No third-party modules.

## What we're looking for

- Code that's correct on messy, real-world input, not just the happy path
- Clear, idiomatic Go that a teammate could pick up
- Sensible decisions where the requirements are open, and the ability to explain them
- Tests aimed at the cases most likely to break
