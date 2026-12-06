# 3. Ship one modular executable

Status: Accepted · 2026-12-06

## Context

Chronova runs on the user's machine and has an initial target of up to 10,000 files per execution.

## Decision

Ship one Go binary per platform. Keep the terminal presentation, filesystem access, and media organization rules in internal boundaries as each feature requires them.

## Alternatives

A separately versioned public library would allow other applications to reuse the engine and add an API maintenance commitment.

## Consequences

One executable is sufficient to start the application. File planning and mutation can be tested without starting the interactive terminal.
