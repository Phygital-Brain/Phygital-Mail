# Go code is built as pure Go, without cgo

The Go programs of Phygital Mail (the `core` and `phygital-mail` binaries) are built and tested with `CGO_ENABLED=0`. This way cross-compiling and releasing need no C toolchain for each platform. Wherever a native library is needed, we use purego or `syscall.LoadLibrary`. SQLite uses the sqlite plugin of mygo (loaded with purego, FTS5 enabled). The keychain uses go-keyring. The native plugin host uses purego `Dlopen` (see [0015](0015-native-plugins-trusted-subprocess.md)).

This rule limits Go code only. The web UI uses React/TypeScript (see [0012](0012-native-shell-web-content.md)). Platform bridges can use the language of their platform (for example Swift under `native/`), as long as they do not make the Go build depend on cgo.

## Considered Options

- **pimalaya** (Rust mail library): It has no C ABI. We would need cgo or a separate process to use it.
- **DuckDB**: It is made for analytical queries. It does not fit mail, which reads and writes single records often. Its Go driver also needs cgo.
- **Go `plugin` package**: It does not support Windows. It also needs the plugin and the main program to be built with the same Go version.
