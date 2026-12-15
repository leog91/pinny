---
name: verify-pinny
description: Verify a Pinny change when it affects desktop behavior, saved notes, cloud capture, or the sync contract. Use for regression checks and reviews where behavior needs evidence beyond the diff.
---

# Verify Pinny

Read [DEVELOPMENT.md](../../../DEVELOPMENT.md) for the current toolchain and local commands. For sync changes, read the relevant part of the [sync contract](../../../docs/SYNC.md).

## Identify what could regress

State the action a user or client takes and the result they should observe. Trace the callers and persisted or shared data for the changed behavior. Pick the most consequential assumption about compatibility or recovery, then choose a check that would fail if it were wrong.

## Run the checks that fit the change

- **Windows desktop.** Run `go -C Pinny.Go test ./...` on Windows. For an affected UI flow, exercise the running Windows app on synthetic notes in a temporary `--data-dir`. Run the [existing smoke scripts](../../../README.md#performance-experiments) with PowerShell 7 (`pwsh`), which writes their UTF-8 JSON fixtures without a BOM. Use a fresh `dist/Pinny.exe` and pass `-Variants active-go` to `Benchmarks/Smoke-Persistence.ps1`. Record a WSL cross-build as build evidence.
- **Storage and transfer.** Start with representative pre-change JSON and exercise the real save, reload, or import path as applicable. Check the persisted result as well as what the UI displays. For a changed failure or cancellation path, check that existing notes are still recoverable.
- **Cloud and PWA.** Use the [local Worker and browser checks](../../../cloud/README.md#local-and-android-smoke-checks). Run the affected tests from `cloud/` and apply local migrations when the schema changes. For changes to an interactive flow, exercise it in a real browser against the local Worker. Follow the documented device checks when behavior depends on an installed Android PWA.
- **Desktop-to-cloud sync.** Follow the changed field or state transition across the client and Worker. For retry changes, check that a repeated delivery preserves one logical note and that local content survives a failed attempt. Use synthetic data and a local Worker/D1 instance.

## Report evidence

Name the commands or user actions actually run, their outcomes, and any relevant checks still pending. For a review finding, give the triggering condition, its user-visible consequence, and the code location or evidence. If the required platform is unavailable, run the checks the current environment supports and identify the remaining runtime check.

Inspired by pstack’s [blast-radius review](https://github.com/backnotprop/pstack/tree/main/skills/blast-radius) and [project verification](https://github.com/backnotprop/pstack/tree/main/skills/create-verification-skill) skills.
