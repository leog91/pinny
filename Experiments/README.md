# Frozen Pinny UI comparisons

These are the app versions used to compare UI technologies. Continue normal product development in `../Pinny.Go/`.

These snapshots remain Windows runtime comparisons. They do not need to build
when working on cloud/web or future clients on another OS. See [development
across operating systems](../DEVELOPMENT.md) for the active project's WSL workflow
and [the sync plan](../docs/SYNC.md) for planned cloud work. New sync features
belong in the active components, not these snapshots.

| Folder | Purpose |
| --- | --- |
| `Pinny.WpfBaseline/` | Copy of the WPF app at the 27 September 2026 comparison point. |
| `Pinny.WinForms/` | Windows Forms version of the same note workflow. |
| `Pinny.Win32/` | C#/.NET version using Win32 window and drawing APIs. |
| `Baseline/` | Copied note model and JSON storage code shared by these three snapshots only. |

The WPF snapshot owns its XAML, code-behind, and icon. The other two C# builds reference only the copied baseline model, storage, and icon. None references the active Go source. This means editing the active app will not silently change the benchmark builds.

Treat the three C# folders as frozen when adding features. If a new comparison is useful later, create a new snapshot rather than changing these reference builds. They use separate `%LOCALAPPDATA%\Pinny.Baseline\<UI>\` default folders; `--data-dir` overrides that path for isolated tests.

`Pinny.Rust/` and `Pinny.Go/` are additional independent Win32 experiments for runtime cost comparisons. Rust creates benchmark notes in memory. Go saves and restores notes in the same JSON format as the C# builds, using its own default data directory. The Go experiment is the frozen source from which the active `../Pinny.Go/` app was copied. Both experiments are included in the [single five-build benchmark](../Benchmarks/README.md). See [native build and run commands](../Benchmarks/README.md#rust-and-go-win32-experiments).

From the repository root on Windows, run `Benchmarks\Publish-Baseline.ps1` with the .NET 8 SDK to produce the three double-clickable executables in `dist\baseline-2026-09-27\`. See [benchmark method and results](../Benchmarks/README.md).

The [Blood UI](Pinny.Blood/README.md) and [Blood Win32](Pinny.BloodWin32/README.md)
experiments are opt-in candidates in the Windows comparison runner. They use the
same Blood compiler and synthetic workload, with GPU-rendered and direct Win32
interfaces respectively.
