# TODO

Open items and known limits at 1.3.0. Nothing here stops the example from
building, running or answering a client as [README.md](README.md) describes. Where
a line has a `ref:` tag, quote it when you contact Chipkin support.

## Known gaps

- **This port still carries its own cgo callback trampolines** instead of using the
  stack's importable Go adapter (`adapters/golang/`). This example loads the
  stack library at run time, so it can report a missing library, answer `--help`
  and `--version` without it, and find it in the submodule's `dist/`. The adapter
  can do this since 6.4.0, with the build tag `casbacnetstack_dynamic`, so this
  port can now switch to it; then delete `cgobridge/trampolines.c` and the trampolines in
  `cgobridge/callbacks.go`. (ref: stack #5303) The adapter already carries the
  DeviceCommunicationControl callback this example needs (stack #5260, 6.3.0).
- **The Linux build and the release workflow are not verified.** The stack library is
  built with the stack's CMake presets (see the README) and the Windows job combines
  the Visual Studio image with a MinGW-w64 gcc for cgo. This was checked on Windows
  only; `.github/workflows/release.yml` has not been run since it changed to use the
  presets.
- **`common/` sends a frame the stack marks as a broadcast to the one address the stack
  gave, as a unicast.** The shared `common/` helper (the same design is in every
  example of the series) does this, so a router or gateway's reply that cl. 6.4.2
  requires to be a broadcast goes only to the requester. No effect on this sensor has
  been observed. Fix: change `common/`, then copy it into every example.
- **The device hears its own broadcasts.** The operating system delivers a datagram
  sent to the subnet broadcast address back to the sending socket, so the start-up
  I-Am (and any Who-Is answer) is received by the device itself. It is harmless on a
  sensor. Since stack 6.x `1e7dffe2b` a router's BACnet/IP port drops its own looped-back
  broadcast, so on a router this no longer becomes a broadcast storm; a device with
  no router port, like this one, still receives its own. (ref:
  stack #4604)

## Not implemented, on purpose

- **No WriteProperty, no COV, no alarming, no scheduling, no trending.** A B-SS Smart
  Sensor is read-only (ANSI/ASHRAE 135-2024 Annex L.4.5), and a WriteProperty gets a
  Reject `unrecognized-service`.
- **The Device's `Object_Name` and instance are set at start-up** (`--deviceName`,
  `--deviceID`), not over the network, and are not kept across a restart. Start the
  example with the same options each time.
- **The sensor readings are simulated.** Replace the simulation in `main.go` with your
  own sampling to use real hardware (TUTORIAL.md explains how).
- **No `--xml` option** (the C++ example has one).

## Smaller notes

- The interactive commands are line-mode (key + Enter, `u`/`d` for the arrows)
  because Go's standard library cannot read raw key presses. TUTORIAL.md
  "Interactive keys are a simplification".
