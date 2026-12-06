# 1. Use Go 1.27.4

Status: Accepted · 2026-12-06

## Context

Chronova is a local interactive terminal application that should be distributed as a binary for each supported platform.

## Decision

Use Go 1.27.4 and set the same toolchain version in the project, CI and release workflow.

## Alternatives

Rust was also considered for native binaries and explicit error handling. The user selected Go.

## Consequences

Development and CI use a pinned Go release. The project can use the standard test runner to verify filesystem behavior on each platform.
