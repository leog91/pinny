# Blood UI comparison notes

- Blood 0.0.23 (`#5451f8f8`), release target `windows-x64`, with Clang and
  lld-link 21.1.8, Windows SDK 10.0.26100 and MSVC runtime libraries
  14.44.17.14. The Blood executable uses the Windows GUI subsystem.
- Rust Win32 and Go Win32 executable hashes match the frozen binaries from the
  [November Rune comparison](../2026-11-16-rune-comparison-02/README.md).
  They were measured again alongside Blood on this machine.
- One warmup and three measured launches per variant and note count.
  The runner settled for three seconds per launch and sampled idle behavior
  for at least five seconds per measured launch.
- Blood requests a 320 × 320 client area. The report records the outer window
  dimensions, which include standard Windows chrome. Rust and Go request
  320 × 320 outer windows. The workload compares these UI implementations,
  including their rendering and window setup costs.
- The Windows smoke check exercised the blank note, New, per-window close,
  last-window exit, and invalid note count. Text editing was outside that check.
