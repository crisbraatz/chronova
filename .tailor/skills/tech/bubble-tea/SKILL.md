---
name: chronova-bubble-tea
description: Build and test the Chronova interactive terminal interface with Bubble Tea v2.
license: MIT
---

# Bubble Tea for Chronova

- Use `charm.land/bubbletea/v2` at the version pinned in `go.mod`. Start the application from the bare executable. Render the choices and key hints inside the interface.
- Keep the selected screen, focus, and operation status in the model. Handle keys, window size, and results as messages in `Update`. Build the current view from model state.
- Start slow filesystem work with commands and report results through messages. Keep traversal and file changes out of `View` and keep domain rules independent of terminal types.
- Show complete, canceled, and failed operations explicitly. Ensure background results cannot overwrite a newer analysis or change the screen after a canceled operation.
- Adapt the layout to window size. Make the focused option identifiable by its cursor or text as well as its color. Keep destructive actions behind deliberate confirmation.
- Test message sequences by feeding messages to the model. Run screen and keyboard checks in a real terminal when features depend on terminal behavior.

## References

Bubble Tea 2.4.1 documentation accessed on 2026-12-17. See [source details](SOURCE.md).

- [Bubble Tea README at v2.4.1](https://github.com/charmbracelet/bubbletea/blob/v2.4.1/README.md)
- [Bubble Tea v2.4.1 API documentation](https://pkg.go.dev/charm.land/bubbletea/v2@v2.4.1)
- [Bubble Tea v2.4.1 release](https://github.com/charmbracelet/bubbletea/releases/tag/v2.4.1)
