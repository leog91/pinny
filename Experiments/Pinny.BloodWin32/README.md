# Pinny Blood Win32 experiment

This Windows x64 prototype uses Blood 0.0.23, a native Unicode multiline
`EDIT` control and native New and Close buttons. Blood handles the window
procedure, message loop, control creation and layout through Win32 FFI. A C
function registers the window class using the Windows SDK's callback type
and structure layout.
[Blood FFI guide](https://github.com/anomalyco/blood/blob/v0.0.23/docs/guide/ffi.md) ·
[Win32 window documentation](https://learn.microsoft.com/en-us/windows/win32/winmsg/using-windows)

The default opens one blank note. `--notes COUNT` generates 1–100 notes with
the benchmark's two-line text and staggered positions. Each note starts at
320 × 320 outer units, as in the direct Win32 baselines. Text edits live in
the Windows controls for the life of each note.

## Build and run on Windows

Use the [Blood UI build prerequisites](../Pinny.Blood/README.md#build-on-windows).
Build both Blood variants and the frozen Rust and Go executables:

```powershell
.\Benchmarks\Build-Blood.ps1
.\Benchmarks\Build-Blood.ps1 -Variant Win32
.\Benchmarks\Build-Native.ps1
.\dist\native\Pinny.BloodWin32.exe --notes 5
```

## Measure

The [recorded Windows run](../../Benchmarks/runs/2026-12-25-blood-win32/README.md)
includes the raw measurements, GPU counters and per-variant ranges.

Run all four variants together in PowerShell 7 so both Blood implementations
are sampled on the same desktop under the same benchmark settings:

```powershell
.\Benchmarks\Measure-Comparison.ps1 -Variants 'Blood UI','Blood Win32','Rust Win32','Go Win32' -Repetitions 3 -SettleSeconds 3 -CpuSeconds 5
```

The two Blood variants share the compiler version, release target and
synthetic workload. Blood UI uses a GPU-rendered editor and requests a
320 × 320 client area. Blood Win32 uses native controls and requests a
320 × 320 outer window. The measurements compare both UI implementations,
including the differences in controls and window sizing.
[Benchmark method](../../Benchmarks/COMPARISON.md)
