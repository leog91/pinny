# Pinny Blood UI experiment

This Windows x64 prototype uses Blood 0.0.23 and its `pkg/ui` Win32,
Direct3D 12 and DirectWrite backend. Blood's Windows support is experimental
in the 0.x series. [Pinned release](https://github.com/anomalyco/blood/releases/tag/v0.0.23) ·
[Windows build guide](https://github.com/anomalyco/blood/blob/v0.0.23/docs/windows-bootstrap.md)

The prototype opens Light-themed note windows with a multiline field and New
and Close buttons. `--notes COUNT` generates 1–100 notes with the same two-line
text and staggered positions as the Windows comparison. The default opens one
blank note. The workload is in memory.

## Build on Windows

Use the Blood 0.0.23 Windows release, Clang 16 or newer with `lld-link.exe`,
and the x64 MSVC libraries and Windows SDK. Run from an x64 Developer
PowerShell with Blood and LLVM on PATH, or pass `-BloodExe` to select the
compiler explicitly.

```powershell
.\Benchmarks\Build-Blood.ps1
.\dist\native\Pinny.Blood.exe --notes 5
```

The script verifies the compiler version and the SHA-256 of the matching UI
source archive, then builds a release executable. Downloads, staged source and
the executable go under ignored `dist/`. Pass `-SourceArchive` to use an
already downloaded copy of the archive.

## Measure

The [December 2026 Windows results](../../Benchmarks/runs/2026-12-25-blood-ui/README.md)
compare Blood UI with the frozen Rust and Go Win32 builds.
The [Blood Win32 experiment](../Pinny.BloodWin32/README.md) uses the same
compiler and workload with native controls.

Build the frozen Rust and Go comparisons with `Benchmarks/Build-Native.ps1`.
Then run the comparison from PowerShell 7 on the Windows desktop:

```powershell
.\Benchmarks\Measure-Comparison.ps1 -Variants 'Blood UI','Rust Win32','Go Win32'
```

The runner measures visible and responsive window startup, private working
set, private bytes, idle CPU and available GPU counters for one and five
windows. Rust Win32 and Blood UI synthesize their input. Go Win32 reads the
isolated JSON fixture. Startup ends at window responsiveness and a compositor
flush. Blood requests 320 × 320 client units, and the runner records outer
window dimensions. See the [comparison method](../../Benchmarks/COMPARISON.md)
for what the measurements cover.
