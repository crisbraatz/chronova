# Chronova code exemplar

Folder analysis is the first delivered feature. Use these files as references for future work.

| Layer | Reference | Practice |
| --- | --- | --- |
| Entry point | [`main.go`](../cmd/chronova/main.go) | Validate the interactive terminal and report startup errors at the command boundary. |
| Terminal presentation | [`model.go`](../internal/terminal/model.go) | Drive the view through model messages and discard results from stale scan requests. |
| Collection analysis | [`scan.go`](../internal/collection/scan.go) | Keep reads root-scoped and report incomplete input separately from successful counts. |
| Format identification | [`format.go`](../internal/mediaformat/format.go) | Use a small content-based interface independent of paths and terminal state. |
