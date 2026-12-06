# 2. Use Bubble Tea 2.2.0

Status: Accepted · 2026-12-06

## Context

The terminal interface needs keyboard navigation and must remain responsive during local file operations.

## Decision

Use Bubble Tea 2.2.0. Keep terminal state in the model and run potentially slow work through commands that return messages.

## Alternatives

tview supplies ready-made terminal widgets. Bubble Tea provides an explicit state and message model for custom navigation.

## Consequences

The model can be tested independently of terminal rendering. The application must restore terminal state when exiting.
