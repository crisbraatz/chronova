# Go idioms

## Handle failures early

Avoid nesting the successful path inside a conditional branch:

```go
entries, err := os.ReadDir(folder)
if err == nil {
    return len(entries), nil
}
return 0, err
```

Prefer an early error return that identifies the operation:

```go
entries, err := os.ReadDir(folder)
if err != nil {
    return 0, fmt.Errorf("read folder: %w", err)
}
return len(entries), nil
```

## Put context in the name once

Avoid names that repeat their package, such as `catalog.CatalogEntry`. Prefer `catalog.Entry`.

## Review conventions

Group related declarations. Use MixedCaps and Go's conventional initialism casing. Keep interface definitions small and close to their consumers. Use comments to explain reasoning and write complete documentation sentences for exported identifiers.
