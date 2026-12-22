---
name: tinygo-verify
description: Check that a TinyGo change works. Build for the target, check binary size and heap allocations, and run host and QEMU tests. Use after any code change in a TinyGo project and before flashing.
license: BSD-3-Clause
---

# Verify a TinyGo change

If a script reads what the program prints over serial, use the `tinygo-flash` skill before you change the program. It shows how to print output that a script can always capture.

Run these in order. Stop at the first failure and fix it.

## 1. Build for the target

```sh
tinygo build -target=<target> -o /dev/null .
```

## 2. Host tests

Logic that does not import `machine` can be tested with the standard toolchain.

```sh
go test ./internal/...
```

## 3. Heap allocations

```sh
tinygo build -target=<target> -o /dev/null -print-allocs='^(main\.|<module>)' .
```

Any line printed is a heap allocation. Remove the ones in loops and interrupt handlers.

## 4. Size

```sh
tinygo build -target=<target> -o /dev/null -size=short .
```

Compare `flash` and `ram` with the last known values. Use `-size=full` to see which packages grew.

## 5. Tests in QEMU

For code that needs the TinyGo runtime but not real hardware:

```sh
tinygo test -target=cortex-m-qemu ./internal/...
```

Use `riscv-qemu` for RISC-V boards. This needs `qemu-system-arm` or `qemu-system-riscv32` installed.
