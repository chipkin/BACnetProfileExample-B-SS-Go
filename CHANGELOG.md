# Changelog

All notable changes to this example. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Changed

- Updated to CAS BACnet Stack 6.x `1cafa459` (6.4.0, 2026-12-25); no example code
  changed. The PICS Firmware Revision is now 6.4.0.0.
- **VeriBACnet project** refreshed on stack 6.4.0: 52 tests selected, was 43. The run on 2026-12-25 (VeriBACnet 0.22.0, unattended): 35 PASS, 17 SKIP, 0 FAIL.
  `tests/veribacnet/RESULTS.md` still describes an earlier run.
- **Why this port keeps its own cgo bridge:** TODO.md, AGENTS.md and the
  `cgobridge/` comments now name stack #5303. This example loads the stack library
  at run time (to report a missing library, run `--help` and `--version`
  without it, and find it in `dist/`), which the stack's Go adapter can do only
  since 6.4.0. The port has not switched to it yet. The old reason, stack #3968 (the adapter did not compile), is fixed.
  The Wire Tests pass 67/67 on stack 6.3.0.

## [1.3.0] - 2026-12-09

### Added

- **DeviceCommunicationControl (DM-DCC-B), an extra B-SS does not require.**
  `main.go` section 4 checks the optional password (empty = none required;
  the lengths, then every byte, the rule of the C++ edition's
  `PasswordMatches`) and accepts enable and disable-initiation; the service is
  enabled and the callback registered. `cgobridge/` gains the callback's
  trampoline (`RegisterCallbackDeviceCommunicationControl`), standing in for
  the one the stack's Go adapter does not have at 6.1.2. The README, PICS and
  VeriBACnet project files mark it "not required by B-SS".
- **`--dcc-password <string>`** sets that password at start-up (default empty:
  no password required). `--help` lists it, and the start-up says when a
  password is set.
- **`tests/dcc_test.py`** (copied from the C++ edition): a wrong or missing
  password is refused with `password-failure`, the deprecated `disable` with
  `service-request-denied`; disable-initiation and enable with the right
  password are accepted and the sensor keeps answering. Run by
  `run_wire_tests.py`; `configuration_test.py` now expects `--dcc-password` in
  `--help`.

### Changed

- Updated to CAS BACnet Stack 6.x `343774c8` (6.3.0, 2026-12-09). The PICS
  Firmware Revision is now 6.3.0.0, and the VeriBACnet project (device snapshot,
  EPICS and IUT description) is re-captured from the 6.3.0 build.
- The stack library is now found in the submodule's `dist/` folder, where 6.1.2's `cmake --install` puts it (it was `bin/`). The CI workflow, the run-time search and the build instructions all use `dist/`.
- **The device identity is in `main.go` section 1.** The "CHANGE ALL OF THIS
  BEFORE YOU SHIP" block (device name, description, vendor, model) and the
  object instances moved there from `common/constants.go`, where every other
  edition keeps them; `common/` now holds only BACnet enumeration values,
  plumbing and the device's live state.
- **Links to the stack documentation on bacnetstack.com:** the profile and BIBB
  pages, building the examples and presets, the new-device checklist, serving
  property values, the property callbacks, the Network Port, the object types
  and the `BACnetStack_Tick()` lifecycle. The README's "What is BACnet?" now
  points to the BACnet primer.
- **The profile example table** links each profile to its bacnetstack.com page,
  and names the stack issues blocked examples wait on without linking them.
- **README sections in the series order.** The intro no longer tells the port's
  history; "How the Go binding works" is now part of Build; Prerequisites has
  Windows and Linux parts; "What's in this repository" says that section 3 is
  in `property_dispatch.go`; the note about the old MSBuild build is gone; the
  options table says this port has no `--xml`. The README and code describe
  this program instead of what the C++ edition does.
- **Shorter comments:** the property callback section explains the `errorCode`
  argument and the stack's fallback in a few lines and links the tutorial; the
  section headers say what each section does; history notes and undefined terms
  ("Simulation", "BACnet Surface", "Failure Mode", "Peer", "Profile Function",
  "lore-bearing", "Stack Pin") are gone, and the README defines the Wire Tests.
- **TUTORIAL.md** lists what the Network Port and `Reliability` need you to
  serve, and points to bacnetstack.com for object types this example lacks.
- **`tests/discovery_test.py`** describes its three named Network Port reads
  instead of citing issue numbers, in its comments and check messages.
- **TODO.md** no longer has a section about an internal test tool, and the
  long note about the stack's Go adapter is one item, naming the stack issue
  without a link the reader cannot open.
- CI: the checkout no longer leaves the access token in `.git/config`
  (`persist-credentials: false`). The Wire Tests step's comment no longer uses
  internal terms.
- docs/PICS.md gives Firmware Revision 6.1.2.0, the stack this example is built
  on.

### Fixed

- `getPropertyUnsignedInteger` no longer has a branch for the Network Port's
  `APDU_Length` (its comment called it `Max_APDU_Length_Accepted`, a Device
  property): the stack answers it for a BACnet/IP port and never asks.
- A too-long character string is cut to `maxElementCount - 1` bytes: the stack
  refuses a string that fills its whole buffer.
- `property_dispatch.go` and TUTORIAL.md said a missed `Object_Name` reads back
  as `"undefined"` and that a Network Port's `APDU_Length` errors; with this
  stack a missed `Object_Name` reads back as `"Object <type>,<instance>"`.
- **The VeriBACnet project matches this build again**, so its 7.1.1 and 7.1.3
  pass (they failed). The device snapshot is re-captured; the EPICS and IUT
  description give Firmware_Revision 6.1.2.0 (they had 6.0.23.0), and the EPICS
  lists the Network Port's BBMD_Accept_FD_Registrations,
  BBMD_Broadcast_Distribution_Table and BBMD_Foreign_Device_Table, which stack
  6.1.2 lists on every BACnet/IP port it can make a BBMD (Table 12-71.3,
  footnote 4).

## [1.2.1] - 2026-11-02

Built on CAS BACnet Stack 6.x (`1e7dffe2b`).

### Changed

- **Updated to CAS BACnet Stack 6.x `1e7dffe2b`.** The README and PICS name the
  new version. In this stack a router's BACnet/IP port no longer acts on its own
  broadcast looped back by the host (cas-bacnet-stack#4604); this sensor is not a
  router, and still hears its own start-up I-Am, which is harmless.
- **A BACnet client on the same computer still hears the device's I-Am and
  I-Have** (`cgobridge/callbacks.go`). This stack version leaves the address of a
  broadcast it chooses itself, such as the I-Am that answers a Who-Is, to the
  application, and the example sends it to the local subnet broadcast address.
  That reaches only the device's own UDP port, so the example also sends the same
  frame as a unicast to the last client that wrote to it from another UDP port.
- **README:** the profile example table is the same in every example. The five
  blocked examples (B-ACC, B-AACC, B-AS, B-ACCR, B-DAP) name the stack issue they
  wait on, and B-LSC is no longer marked in progress.

## [1.2.0] - 2026-10-27

Built on CAS BACnet Stack 6.x (`69b6249f`).

### Added

- **`--deviceName <text>`** sets the Device's Object_Name at start-up, like
  `--deviceID` sets its instance (ASHRAE 135-2024 cl. 12.1.1.3, 12.1.1.4).
  Object_Name must be unique on the internetwork, so two units could not share
  the compile-time name. The default is unchanged (`Chipkin Example B-SS`). A name
  must be 1..255 bytes with no control characters, otherwise the example warns and
  keeps the default. The name is not writable over the network. Documented in the
  README, PICS and TUTORIAL.
- **Wire Test** `tests/configuration_test.py` checks `--deviceID` and `--deviceName`
  over Who-Is, ReadProperty and Who-Has, and that `--help` lists exactly the
  options the example reads.

### Changed

- **Updated to CAS BACnet Stack 6.x `69b6249f`.** No change to the Go code.
- **Wire Tests default to this example's own port, 47822.** Runs that pass `--port`
  are unchanged.
- **PICS** now cites the CAS BACnet Stack's property profiles for the
  objects-and-properties tables.

### Fixed

- **PICS: Database_Revision is 5**, not 0. The stack adds one per object created at
  start-up (cl. 12.11): the Device and its four objects.

### Compatibility

- **The stack library is built with the stack's CMake presets.** The stack no
  longer ships Visual Studio or Linux makefile projects. On Windows use
  `cmake --preset windows-x64-dll`, `cmake --build --preset windows-x64-dll-release`
  and `cmake --install build-windows-x64-dll --config Release` (the `-vs2022`
  presets for Visual Studio 2022); on Linux use `linux-x64-release-shared`. The
  install step puts the library in the submodule's `bin/`, where the example
  looks for it. CMake is now a prerequisite. See the README.
- **Go still needs cgo and a C compiler** (MinGW-w64 gcc on Windows, gcc on
  Linux), separate from the compiler that builds the stack library.

## [1.1.0] - 2026-10-16

Built on CAS BACnet Stack 6.x (`64b2cfac`, 6.0.23). This is the first tagged
release; it includes everything from the earlier 1.0.x development builds.

The sensor now performs the B-SS Profile Function with live readings and a
failure mode, matching the C++ example 1.3.0.

### Added

- **First Go B-SS (Smart Sensor) example** for the CAS BACnet Stack. It has a
  Device (instance 389001), Analog Input 1, Binary Input 1, Multi-State Input 1
  and Network Port 1; ReadProperty, Who-Is / I-Am and Who-Has / I-Have; options
  `--port`, `--deviceID`, `--version` and `--help`; interactive commands; and a
  clean Ctrl+C shutdown. See `docs/objects.json` and `docs/PICS.md`.
- **Sensor simulation.** Once a second Analog Input 1 ramps between 18.0 and 26.0
  C in 0.5 C steps, Binary Input 1 toggles every 3 s and Multi-State Input 1 steps
  1, 2, 3 every 4 s.
- **Analog Input 1 `Reliability`** reads `open-loop` while a simulated sensor wire
  is broken, and the FAULT bit of `Status_Flags` follows (cl. 12.2.7, 12.2.9).
- **Wire Tests** under `tests/` (discovery, sensing, failure modes), run against
  the built example (`build/BACnetExampleBSS`).
- `TODO.md` records a defect in the stack's Go adapter that this example works
  around.

### Changed

- **Protocol_Revision 30** and **segmentation supported**, from the stack.
- **The Device is named "Chipkin Example B-SS"** (was "Rainbow") so examples on
  the same network can be told apart.
- **The stack's adapter is used in place.** The stack's generated C++ adapter
  (`adapters/cpp/`) is compiled through cgo from the submodule; the stack's own Go
  adapter does not compile at this pin, so `cgobridge/` supplies the callback
  trampolines. No copy of the adapter is vendored.
- **The stack library is loaded at run time and releases ship without it.** It is
  looked up next to the executable, then in `submodules/cas-bacnet-stack/bin/`
  in a development checkout. If it is missing the example prints a clear message
  (the file name and every folder searched, that the stack is a licensed Chipkin
  product) and exits with code 1. `--help` and `--version` work without it.
- Start-up follows the C++ example: `--help` / `--version` before the socket, the
  version banner, the listening port, the start-up I-Am, then `ready`. Interactive
  commands (`h`, `q`, `u`, `d`, then Enter) are read from stdin, and a `q` written
  to a pipe quits at once.
- `common/` 1.1.0 (see `common/CHANGELOG.md`).

### Fixed

- **Network Port 1 properties a client could not read** (`IP_DNS_Server`,
  `FD_BBMD_Address`, `FD_Subscription_Lifetime`) now return values. Fixed by the
  stack update.
- **`Application_Software_Version` and `Firmware_Revision` were stale.** The first
  now follows the example's version, the second is built from the running stack's
  version.

### Compatibility

- Build with explicit package paths (`go build .`, `go vet . ./cgobridge ./common`), not
  `./...`, which recurses into the stack submodule and fails.
