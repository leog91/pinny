# Pinny Windows UI comparison

Recorded UTC: 2026-12-25 18:22:37. Medians of 3 measured runs per implementation and note count; warmup: True.

This is a new measurement series. The [September 2026 report](../../README.md), CSV, charts, scripts, and five original experiment sources remain unchanged. See [method changes and reasons](../../COMPARISON.md).

[Raw runs](results.csv) · [Summary CSV](summary.csv) · [GPU samples](gpu-samples.csv) · [Environment and binary hashes](environment.json) · [Chart](comparison.svg) · [Size, for curiosity](SIZE.md)

[Build, verification and interpretation notes](NOTES.md)

## Results

Memory is MiB. CPU is percent of one logical core, so 100% means one core busy. GPU memory columns are median per-run observed peaks; engine utilization is a sum across owned engine instances, not whole-device utilization.

| Implementation | Notes | Private working set | Private bytes | First visible ms | All responsive ms | Idle CPU % | GPU dedicated | GPU shared | GPU engines % |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Rust Win32 | 1 | 1.3 | 1.9 | 34.5 | 44.4 | 0.000 | unavailable | unavailable | unavailable |
| Go Win32 | 1 | 2.5 | 13.6 | 48.6 | 61.6 | 0.000 | unavailable | unavailable | unavailable |
| Blood UI | 1 | 57.7 | 123.7 | 300.4 | 315.2 | 0.000 | 15.6 | 24.5 | 0.000 |
| Rust Win32 | 5 | 1.3 | 1.9 | 34.8 | 83.6 | 0.000 | unavailable | unavailable | unavailable |
| Go Win32 | 5 | 2.5 | 13.6 | 34.3 | 86.0 | 0.000 | unavailable | unavailable | unavailable |
| Blood UI | 5 | 180.8 | 341.6 | 273.0 | 440.9 | 0.000 | 71.3 | 119.1 | 0.000 |

## Variability

Ranges are observed minima–maxima, not confidence intervals. Small startup differences near the polling/scheduling interval should not drive a framework decision.

| Implementation | Notes | Runs | Private working set range MiB | First visible range ms | All responsive range ms |
| --- | ---: | ---: | ---: | ---: | ---: |
| Rust Win32 | 1 | 3 | 1.3–1.5 | 33.1–58.9 | 40.6–60.5 |
| Go Win32 | 1 | 3 | 2.4–2.7 | 35.4–49.8 | 41.8–67.8 |
| Blood UI | 1 | 3 | 57.5–57.7 | 284.4–305.6 | 296.0–325.2 |
| Rust Win32 | 5 | 3 | 1.3–1.3 | 33.6–36.0 | 81.6–84.8 |
| Go Win32 | 5 | 3 | 2.4–2.5 | 34.1–43.4 | 84.5–87.6 |
| Blood UI | 5 | 3 | 180.6–180.8 | 269.1–281.4 | 439.1–444.7 |

## Build and workload

OS: Microsoft Windows NT 10.0.26300.0. CPU: AMD Ryzen 5 7600X 6-Core Processor             . GPU: AMD Radeon(TM) Graphics, NVIDIA GeForce RTX 4070.

Settling: 3 seconds after all windows respond. Idle sampling: at least 5 seconds; actual duration is recorded per run. Seed: 20261116.

| Implementation | EXE MiB | Input |
| --- | ---: | --- |
| Rust Win32 | 0.28 | synthetic |
| Go Win32 | 2.73 | JSON |
| Blood UI | 1.19 | synthetic |

EXE size covers the executable on disk. Framework libraries and native drivers may allocate or extract additional data at runtime.

## Geometry and remaining limits

| Implementation | Notes | Observed outer size and window DPI |
| --- | ---: | --- |
| Blood UI | 1 | 336x359@96dpi |
| Blood UI | 5 | 5 × 336x359@96dpi |
| Go Win32 | 1 | 320x320@96dpi |
| Go Win32 | 5 | 5 × 320x320@96dpi |
| Rust Win32 | 1 | 320x320@96dpi |
| Rust Win32 | 5 | 5 × 320x320@96dpi |

- Startup ends at visible windows / WM_NULL responsiveness plus a compositor flush. It does **not** prove first rendered text or GPU completion.
- All implementations request the same Light-note workload. Different DPI awareness, layout engines, wrapping and native controls can still produce different physical geometry; inspect the table above before treating the runs as pixel-equivalent.
- The input mode is recorded per variant. Synthetic workloads generate content in memory. JSON workloads load isolated fixtures, with persistence behavior varying by implementation. The suite measures UI costs.
- GPU counters are best effort and per process. Unavailable includes no matching instance. Zero is a sampled zero. Driver/compositor allocations outside the process are excluded; GPU and CPU memory can overlap and must not be added into a claimed total.
- Notes are staggered and overlap, matching the original workload. Initial editor focus/caret behavior is framework-dependent; caret state and occlusion can affect idle activity. Background machine activity and warm OS/driver caches remain uncontrolled.
- No language-wide performance conclusion follows from these implementations. The active Go application is outside this frozen comparison.
