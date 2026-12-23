---
name: tinygo-build-test
description: Build the TinyGo compiler from source and pick the right tests for a change. Use when working in a checkout of the tinygo repo, after changing the compiler, runtime, machine package, or standard library.
license: BSD-3-Clause
---

# Build and test TinyGo

Use the `tinygo-contributing` skill first if this is for a contribution.

Run all commands from the root of the tinygo repo. `make help` lists the common targets.

## 1. Get the submodules

```sh
git submodule update --init --recursive
```

## 2. Get LLVM

Check for an existing build first.

```sh
ls llvm-build/bin/llvm-config
```

If it is missing, ask the person before you build it. It can take over an hour and needs CMake and Ninja.

```sh
make llvm-source llvm-build
```

On Windows add `CCACHE=OFF`. To use an LLVM from the system instead, follow https://tinygo.org/docs/guides/build/bring-your-own-llvm/.

`make`, `make test`, and `make golden-check` need `llvm-build`. With a system LLVM, use Go directly. These commands expect LLVM 22. For another version add its tag, like `-tags llvm23`.

```sh
go build -o build/tinygo .
go test -timeout=1h ./transform
```

## 3. Generate the device files

Chip register files under `src/device/` are generated and not committed. Without them most boards do not build.

```sh
make gen-device
```

To save time, generate one family, like `make gen-device-rp` or `make gen-device-nrf`. Never edit the generated files.

## 4. Build the compiler

With a system LLVM, use the `go build` command from step 2 instead of `make`.

```sh
make
./build/tinygo version
```

Changes in `src/` do not need a new compiler build. Changes in packages like `compiler`, `transform`, `interp`, `builder`, or `loader` do.

## 5. Pick the tests

Always run these.

```sh
make fmt-check
make lint
make spell
```

Then run what fits the change. With a system LLVM, replace `make test` with `go test` as in step 2.

| Change | Command |
|--------|---------|
| One compiler package | `make test GOTESTPKGS=./transform` |
| One test | `make test GOTESTPKGS=./compiler GOTESTFLAGS="-run TestCompiler"` |
| Expected IR output changed on purpose | `make golden-check`, then read the diff |
| Runtime or language behavior | `make test GOTESTPKGS=.` |
| Standard library support | `make tinygo-test-fast` |
| WebAssembly | `make wasmtest` and `make tinygo-test-wasip1-fast` |
| Boards or `machine` | `make smoketest-<group>`, like `make smoketest-rp2xxx` |
| Anything large | `make test` and `make smoketest` |

`make test` can take a long time. It needs these tools, and tests fail when one is missing or too old.

- Node.js 22 or later
- QEMU, with `qemu-system-arm`, `qemu-system-riscv32`, and `qemu-user`
- `simavr`
- `wasmtime` and `wasm-tools`

Show the `wasmtime` and `wasm-tools` versions that CI uses.

```sh
grep -E 'WASM(TIME|_TOOLS)_RELEASE:' .github/workflows/linux.yml
```

Ask the person before you install anything. The smoke test groups are listed at the top of `make/smoketest.mk`.

All checkouts share one TinyGo cache. If `TestSizeFull` fails and the output shows paths from another checkout, run it again with an empty cache. This command is for Linux.

```sh
XDG_CACHE_HOME=$(mktemp -d) make test GOTESTPKGS=./builder GOTESTFLAGS="-run TestSizeFull"
```

On macOS, TinyGo ignores `XDG_CACHE_HOME`. Clear the cache with `./build/tinygo clean` instead. This empties the cache for every checkout, so ask the person first.

A smoke test only shows that the code builds. Changes to `machine` or a chip runtime also need a test on real hardware. Ask the person before you flash a board.

## 6. Report

Tell the person which tests you ran, which failed, and which you skipped. Do not say a change works on hardware unless it ran there.
