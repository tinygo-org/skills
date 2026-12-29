---
name: tinygo-profile
description: Record CPU and heap profiles of TinyGo tests, benchmarks, or programs on Linux, macOS, or WebAssembly, and read them with pprof. Use when the user asks why TinyGo code is slow or where it allocates memory.
license: BSD-3-Clause
compatibility: Needs TinyGo 0.46 or later and pprof.
metadata:
  tinygo-version: "0.46.0-dev"
---

# Profile a TinyGo program

## Install pprof

```sh
go install github.com/google/pprof@latest
```

The commands below call it `pprof`. It is in `$(go env GOPATH)/bin`. Do not use `go tool pprof`, it can show wrong function names for TinyGo binaries. Put `llvm-symbolizer` from LLVM on `PATH` to get file and line numbers and inlined functions. Without it, an inlined function is counted in its caller.

## Where it works

| Profile | Linux | macOS | WebAssembly | Microcontrollers |
|---------|-------|-------|-------------|------------------|
| CPU | amd64 and arm64 | yes | no | no |
| Heap | yes | yes | yes | no |

- CPU profiles need `-scheduler=threads`, the default on Linux and macOS.
- If a profile cannot be recorded, the file is empty and the error names the flag to add.

## CPU profile of a benchmark

```sh
tinygo test -run='^$' -bench=. -cpuprofile=cpu.out ./pkg
pprof -top cpu.out
pprof -list 'BenchmarkName' cpu.out
```

`tinygo test` keeps the test binary in the current directory, named after the package directory, like `pkg.test`, and `pkg.test.dSYM` on macOS. pprof reads function names and lines from them, so keep them until you are done. Each profile run rebuilds and overwrites the binary, so read one profile before you record the next.

## Heap profile of a benchmark

```sh
tinygo test -run='^$' -bench=. -memprofile=mem.out ./pkg
pprof -sample_index=alloc_space -top mem.out
```

`-memprofile` adds the build flags heap profiles need. It uses `-gc=precise` unless you pass `-gc`. Use `-sample_index=alloc_objects` to count allocations instead of bytes.

The first function in the `-top` list allocates the most itself. Report that name and stop. Record another profile or look for `llvm-symbolizer` only if the user needs file and line numbers or inlined functions.

The same command works with `-target=wasip1`. There it also records stacks, which makes the program slower, so do not use its benchmark times.

To record every allocation instead of a sample, build the binary and pass the rate yourself:

```sh
tinygo test -c -gc=precise -tags=tinygo.memprofile -o pkg.test ./pkg
./pkg.test -test.run='^$' -test.bench=. -test.memprofile=mem.out -test.memprofilerate=1
```

## Profile a program

Use `runtime/pprof` as in Go. Heap profiles need `-tags=tinygo.memprofile` and `-gc=precise` in the build, and `-memprofile-stacks` on WebAssembly.

```go
f, err := os.Create("cpu.out")
if err != nil {
	println(err.Error())
	return
}
runtime.SetCPUProfileRate(500) // samples per second, before StartCPUProfile
if err := pprof.StartCPUProfile(f); err != nil {
	println(err.Error())
}
run()
pprof.StopCPUProfile()
f.Close()

h, err := os.Create("heap.out")
if err != nil {
	println(err.Error())
	return
}
if err := pprof.WriteHeapProfile(h); err != nil {
	println(err.Error())
}
h.Close()
```

```sh
tinygo build -g -gc=precise -tags=tinygo.memprofile -o prog .
./prog
pprof -top cpu.out
pprof -sample_index=alloc_space -top heap.out
```

## Before you profile

Profiles show where time goes now. To see which lines allocate, without running the program, use `-print-allocs` as in `references/memory-and-allocs.md` in the `tinygo` skill.
