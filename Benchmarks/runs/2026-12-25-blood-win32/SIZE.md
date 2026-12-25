# Size, for curiosity

A development side note, not a performance ranking. These numbers describe these particular implementations and packaging choices.

| Implementation | Published EXE MiB | App source files | Source lines | Source KiB |
| --- | ---: | ---: | ---: | ---: |
| Rust Win32 | 0.28 | 1 | 483 | 20.4 |
| Go Win32 | 2.73 | 2 | 915 | 25.5 |
| Blood UI | 1.19 | 2 | 95 | 2.9 |
| Blood Win32 | 0.11 | 4 | 241 | 9.7 |

- Source lines include blanks, comments and tests in the counted .cs, .xaml, .go, .rs, .blood and .c files. Blood manifests count as .blood files. Build output, dependency trees, lockfiles and icons are excluded. Shared C# model and storage source counts toward each implementation that compiles it.
- The executable sizes cover linked code and bundled resources. The implementations also use Windows system components, and GPU-rendered variants use graphics drivers.
- Source counts cover the app files listed above. Toolkit code and app features differ across variants.
- SDK installations, compiler caches and framework source checkouts are development-only and are not shipped. Their disk usage depends heavily on toolchain versions, shared caches and which targets have been built, so they are not attributed to a language here.
