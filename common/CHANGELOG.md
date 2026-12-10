# Changelog - `common/` (Go edition)

All notable changes to the vendored Go `common/` helpers. The format is
based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Removed

- The example's device identity and object model (`DeviceName`,
  `DeviceDescription`, `VendorName`, `VendorIdentifier`, `ModelName`, the
  object instances, `MultiStateInputNumberOfStates`, `MultiStateInputStateText`,
  `NetworkPortInstance`, `MaxApduLength`, `ApplicationSoftwareVersion`,
  `FirmwareRevision`) moved out of `constants.go` into section 1 of the
  example's `main.go`, beside the other configuration, where every other
  edition keeps its "CHANGE ALL OF THIS BEFORE YOU SHIP" block.
  `DeviceState.DeviceName` now starts empty; `main.go` sets it at start-up.

## [1.2.0] - unreleased

The C++ `common/` 3.5.0 `--deviceName` option, for the Go edition.

### Added

- `ParseDeviceNameArg(arguments, defaultDeviceName)`: the Device object's
  Object_Name from `--deviceName <text>`, the same rules as the C++ edition -
  1..`MaxDeviceNameLength` (255) bytes of UTF-8, no control characters (every
  byte >= 0x20 and not 0x7F); anything else prints a warning and keeps the
  default. Object_Name must be unique across the BACnet internetwork
  (cl. 12.1.1.4), so it has to be configurable per unit, like the instance.
- `HandleHelpAndVersionArgsWithOptions(..., showDeviceNameCLIOption)`: pass
  `true` when the example reads `--deviceName`, and `--help` lists it.
  `HandleHelpAndVersionArgs()` is unchanged (it prints exactly what 1.1.0
  printed).
- `DeviceState.DeviceName` (`device_state.go`): the configured Object_Name,
  which the property callbacks serve; `constants.go`'s `DeviceName` is its
  default.

## [1.1.0] - 2026-10-16

Follows the C++ `common/` 3.4.0 conventions (BACnetProfileExample-B-SS-CPP).

### Changed

- `GetLocalIPv4()` reads the real netmask of the primary interface (the one the
  OS routes outbound traffic through) instead of assuming a /24, and returns
  `Found`. With no interface: address and mask 0.0.0.0 and the limited
  broadcast 255.255.255.255, as the C++ helper does (was 127.0.0.1/8).
- `PrintVersion()` prints the series' three version lines (example, CAS BACnet
  Stack, `common/`); `PrintHelp()` / `HandleHelpAndVersionArgs()` print the C++
  helper's `--help` text and the interactive command list (`h`, `q`, `u`, `d`).
- `ParsePortArg()` / `ParseDeviceIDArg()` accept only a whole decimal token and
  print the C++ helper's warning for an invalid value, keeping the default.
- `SummarizeBacnetFrame()`: the one-line RX / TX frame summary (service, reject
  and abort names), as the C++ helper prints.
- `DeviceState` gains the Binary Input and Multi-State Input values and Analog
  Input 1's `Reliability` (the Simulation's state).
- `constants.go`: Reliability values, the `Reliability` property identifier and
  `ErrorCodeInvalidArrayIndex`.
- The transport callbacks that use `SimpleUDP` (C++ `common/` 3.2.0: a
  broadcast with no connection string goes to the subnet broadcast; 3.4.0: a
  broadcast addressed to this socket itself goes to the subnet broadcast) live
  in `cgobridge/callbacks.go`, because cgo requires `//export` functions to be
  in the package with `import "C"`. `common/` stays cgo-free.

## [1.0.0] - 2026-09-16

### Added

- `simple_udp.go` - application-owned UDP socket (`net.ListenUDP`,
  `net.UDPConn`), non-blocking in effect via a short per-call read
  deadline. Written from scratch: no transport helper exists anywhere in
  `submodules/cas-bacnet-stack/adapters/golang/` (it ships
  `CASBACnetStackAdapter.go` and `propertybufferhelper/` only), matching
  the Rust edition's own "no transport helper to vendor" precedent.
  Poll-based (`Recv()` calls `ReadFromUDP` directly once per stack tick),
  matching the C++/C#/Python/Rust editions' single-threaded model.
- `cas_example_helper.go` - `GetLocalIPv4()` (a UDP-dial probe + assumed
  `/24` netmask, matching the Python/Rust editions' documented deviation -
  Go's standard library can enumerate interfaces but picking the "primary"
  one reliably needs a route-table lookup that is itself
  platform-specific) and CLI argument parsing helpers (`--port`,
  `--deviceID`). **Deviation from the C#/Python/Rust editions of this
  file:** `register_common_callbacks()`/`send_i_am()`/`print_version()` do
  **not** live here - Go's cgo requires every direct `C.BACnetStack_*` call
  and every `//export`ed callback to live in the one package with `import
  "C"`, so those pieces live in `cas_bacnet_stack/` instead, and `main.go`
  calls them directly. See this file's own header comment for the full
  explanation.
- `constants.go` - the BACnet enumeration values this example needs, plus
  this example's own device/object model constants (device name, instance
  numbers, colour names, Multi-State Input state text). Every enumeration
  value matches the BACnet standard and the C++/C#/Python/Rust editions'
  equivalent files 1:1 - ported fresh here (like the Rust edition) because
  the Go adapter, like the Rust one, is a pure callback-binding surface
  with no enumeration constants of its own.
- `device_state.go` - new file (present in the Rust edition too, for the
  same reason; absent from the C++/C#/Python editions, whose
  callback-registration APIs accept closures/delegates that can capture
  `main()`-local state directly). A package-level `DeviceState` value,
  guarded by a `sync.Mutex` and accessed only through `WithState()`, holds
  every piece of mutable device state a `Get*Property` callback needs to
  read. Necessary because cgo `//export` functions must be top-level,
  non-method, non-closure functions - a hard cgo rule (not a style choice,
  unlike Rust's `extern "C" fn` restriction, which is a language-level
  function-pointer-type restriction reaching the same conclusion by a
  different route). See the file's own doc comment for the full
  explanation; this is the single biggest structural difference this
  edition shares with the Rust one, and the reason `cas_bacnet_stack/`
  imports `common` rather than the other way around.

### First Go `common/` in this series - what makes it different from the C++/C#/Python/Rust editions

This is the first Go `common/` in the BACnet profile example series. The
systematic differences versus the other four editions (all targeting the
same `submodules/cas-bacnet-stack` `6.x` branch and the same callback API -
trailing `errorCode` out-param, folded `AddNetworkPortObject()`, `*ForPort`
transport callbacks keyed by Network Port instance - none of that is new
here):

- **Build-time linking (cgo), not runtime dynamic loading.** Unlike C#'s
  implicit P/Invoke resolution, Python's `ctypes.CDLL()`, or the Rust
  edition's explicit `libloading::Library` lazy-load, cgo links the native
  library at **build time** via `#cgo LDFLAGS` (see
  `cas_bacnet_stack/README.md` fix #5). There is no "native library missing"
  exception to catch in Go code - a missing DLL/so fails the OS loader
  before `main()` runs at all, with a native OS error message.
- **A real vendored adapter that needed real fixes** (see
  `cas_bacnet_stack/README.md`) - unlike the C#/Python/Rust adapters, which
  are pure FFI binding surfaces that never shipped broken, the Go adapter
  skeleton had genuinely stopped compiling against the current header.
- **Package-level state for the same underlying reason as Rust, enforced
  by a different mechanism.** cgo's "exported functions must be top-level"
  rule and Rust's "`extern "C" fn` cannot capture" rule both rule out
  closures, but for different underlying reasons (a linker/ABI requirement
  vs. a language-level function-pointer type). The practical result -
  `device_state.go`/`device_state.rs` - is the same shape either way.
- **`common/` does not own callback registration**, unlike every other
  edition's `CASExampleHelper` equivalent - see `cas_example_helper.go`'s
  deviation note above.
