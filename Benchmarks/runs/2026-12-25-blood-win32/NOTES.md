# Blood Win32 and Blood UI comparison notes

## Observed difference

| Median | One note | Five notes |
| --- | ---: | ---: |
| Additional private working set with Blood UI | 56.29 MiB | 179.55 MiB |
| Additional time until all windows responded with Blood UI | 246.9 ms | 361.2 ms |

Blood Win32 was in the same startup and private-memory range as the Go and
Rust Win32 builds. The difference between the Blood builds includes the
toolkit's rendering and window setup, the control implementation, and the
window geometry. Blood UI also recorded dedicated GPU memory peaks of
15.6 MiB and 71.3 MiB at one and five notes respectively.

## Builds and checks

- Both Blood executables use Blood 0.0.23 (`#5451f8f8`), release
  `windows-x64`, Clang and lld-link 21.1.8, Windows SDK 10.0.26100 and
  MSVC runtime libraries 14.44.17.14. Blood Win32 uses the same native
  compiler but draws notes with Win32 controls. Its PE imports include
  User32 and GDI32 and contain no Direct3D, DXGI or DirectWrite imports.
- Both Blood versions and Rust Win32 generate the same two lines in memory.
  Go Win32 reads the equivalent isolated JSON fixture. Blood Win32 uses
  the Windows caption, two native buttons and an editable multiline `EDIT`
  control. Blood UI draws its widgets with its GPU backend and requests a
  320 × 320 client area. The Win32 builds request 320 × 320 outer windows.
- All four executables ran together with the same settings as the
  [initial Blood UI run](../2026-12-25-blood-ui/README.md). Each variant
  ran one warmup and three measured launches per note count, with three
  seconds to settle and at least five seconds for each idle sample.
  The three existing executable hashes match the initial run.
- The Windows smoke check verified each synthetic note's text and outer size,
  a multiline round trip through the native editor with `WM_SETTEXT` and
  `WM_GETTEXT`, New, per-window Close, last-window exit and rejection of an
  invalid note count. The Blood check and lint commands passed.
