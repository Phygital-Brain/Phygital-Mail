# On macOS, disable-library-validation is added to the main program

The official macOS package is signed with a Developer ID and has the hardened runtime on. In this case library validation allows only libraries signed with the same Team ID, so third-party native plugins are always rejected. We tested that `com.apple.security.cs.disable-library-validation` is both necessary and sufficient. The plugin subprocess is `phygital-mail plugin-host`, the same executable as the main program. So in v1 this entitlement is added to the `phygital-mail` main program.

## Consequences

The main process also no longer checks who signed the libraries it loads. A local program that can write into the Phygital Mail install directory can swap in an ad-hoc signed library, which then inherits the system permissions that Phygital Mail has (notifications and so on). The keychain is not affected, because on macOS go-keyring reads and writes through `/usr/bin/security`, and any process of the same user can already read it. A plugin that is not in the list is copied byte by byte into a new file by `Snapshot`, with no quarantine flag, so it does not go through Gatekeeper. What replaces that is the risk notice and the grant by hash.

## Considered Options

Build a small program that only does the loading, `phygital-mail-plugin-host`, put it in `resources/<platform>/bin/`, and give only it this entitlement with `macos.helperEntitlements` of mygo. The main program keeps library validation. The cost is one more `cmd/` and one more `go build` per platform at release time. When we need to tighten this, we switch to this design.
