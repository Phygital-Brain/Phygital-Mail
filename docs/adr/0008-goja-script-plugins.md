---
status: superseded by [0024](0024-pi-moejs-agent-runtime.md)
---

# Script plugins run with esbuild + goja

The TS of a script plugin is compiled to ES2022 by the esbuild library on the Go side (async generators and for-await are lowered). It then runs in goja. This is pure Go, can be preempted with `Interrupt`, and exposes no global object by default. Each plugin has one goja instance, driven by its own goroutine. goja has no memory limit per instance, so we use a heap usage watchdog plus a data size limit on the host side instead. If we need a hard limit, we switch to running in a subprocess.

## Considered Options

- **QuickJS-on-wazero** (dropped on 2026-10-09 after a prototype comparison): `fastschema/qjs` is no longer maintained and is not compatible with the new wazero. An infinite loop hangs the whole process, and it mounts the working directory by default.
