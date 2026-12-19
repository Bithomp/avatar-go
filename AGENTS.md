# Working on avatar-go

This repository ports [Bithomp/avatar-bithomp](https://github.com/Bithomp/avatar-bithomp)
to Go. The primary interface is the library at `github.com/Bithomp/avatar-go/avatar`.
Keep the library and CLI usable with Go 1.26 and cgo disabled.

## Code layout

- `avatar/avatar.go` exposes `Generate` and `WritePNG` and derives the layout
  and colors from the input text. Keep generation independent of filesystem access.
- `avatar/render.go` draws the triangles and handles alpha blending.
- `avatar/figures.go` stores the 254 hashicon patterns. Their order determines
  which avatar is generated for a given input.
- `cmd/avatar` handles arguments, file output, diagnostics, and exit codes.
  Keep rendering in the library. Update the README when changing public behavior.

## Compatibility

Preserve the exact input bytes, including case and whitespace. The reference
uses legacy Keccak-256 and reads the digest as little-endian 16-bit words.
Switching to SHA3-256 would change the avatars.

The default output is a transparent 360×360 PNG. Compare decoded RGBA pixels
because PNG encoders can produce different bytes for the same image. Check
translucent edges when changing rounding, color conversion, or blending.

The reference PNGs in `avatar/testdata` come from `avatar-bithomp` using
hashicon 0.3.0 and canvas 3.2.1. Generate new reference images with that
implementation and record the input strings in `avatar/avatar_test.go`. Keep the
Go tests independent of Node.js and Canvas.

## Local checks

Format changed Go files with `gofmt -w`. Run these checks from the repository root.

```sh
CGO_ENABLED=0 go test ./...
go vet ./...
go build -o bin/avatar ./cmd/avatar
```

For a visual check, run the README example and compare the result with
`avatar/testdata/example.png`. The CLI overwrites the output path.

## Licensing

The project uses Apache-2.0. Preserve the hashicon attribution and license
in `third_party/hashicon/` when modifying the adapted renderer or patterns.
