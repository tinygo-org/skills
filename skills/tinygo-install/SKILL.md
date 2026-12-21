---
name: tinygo-install
description: Install TinyGo, check the installed version, or switch between release, dev, and Docker builds. Use when the tinygo command is missing, the version is wrong, or the user asks for a specific TinyGo version.
license: BSD-3-Clause
compatibility: Scripts need bash, curl, and tar. use.sh runs on Linux. install-dev.sh runs on Linux and macOS.
---

# Install TinyGo

## Check what is installed

```sh
tinygo version
go version
```

Each TinyGo release supports a range of Go versions. If `tinygo version` reports a Go version error, install a supported Go version first.

## Install or switch to a release

```sh
scripts/use.sh 0.40.0
```

The script installs to `~/.local/share/tinygo/<version>` and points `~/.local/share/tinygo/current` at it. Add `~/.local/share/tinygo/current/bin` to `PATH` if it is not there.

On macOS:

```sh
brew tap tinygo-org/tools
brew install tinygo
```

## Install a dev build

The dev build is the latest successful build of the TinyGo `dev` branch.

```sh
scripts/install-dev.sh
```

The script downloads it from the `dev-latest` release to `~/.local/share/tinygo/dev` and points `~/.local/share/tinygo/current` at it. Run it again to update. Run `scripts/use.sh <version>` to go back to a release.

Release page: https://github.com/tinygo-org/tinygo/releases/tag/dev-latest

## Use Docker

No local install needed.

```sh
docker run --rm -v "$PWD":/src -w /src tinygo/tinygo:0.40.0 tinygo build -target=pico -o firmware.uf2 .
```

Docker cannot flash a board. Use a local install for `tinygo flash`.

Docs: https://tinygo.org/getting-started/install/
