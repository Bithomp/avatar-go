# avatar-go

Generate deterministic 360×360 transparent PNG avatars from strings in Go.
This is a port of [Bithomp/avatar-bithomp](https://github.com/Bithomp/avatar-bithomp).
It requires Go 1.26 or newer and runs without Node.js, Canvas, or cgo.

<img src="avatar/testdata/example.png" width="180" height="180" alt="Bithomp avatar for the example UUID">

## Go package

Once published, install the package in your application with
`go get github.com/Bithomp/avatar-go/avatar`.

```go
package main

import (
    "bytes"
    "fmt"
    "log"

    "github.com/Bithomp/avatar-go/avatar"
)

func main() {
    var buf bytes.Buffer
    if err := avatar.WritePNG(&buf, "9dddff8f-be81-4c27-80c8-099327865f3f"); err != nil {
        log.Fatal(err)
    }
    fmt.Println("PNG bytes:", buf.Len())
}
```

Use `avatar.WritePNG(w, text)` with any `io.Writer`, including a file or HTTP
response writer. For in-memory image processing, `avatar.Generate(text)` returns
a fresh `*image.NRGBA`. Both functions use the exact input string, including
case and whitespace. No pre-hashing is needed.

### XRPL and Xahau addresses

For an XRPL or Xahau account, convert the classic address (`r...`) to an
X-address with [xrpl-go-api](https://github.com/Bithomp/xrpl-go-api).
Pass the X-address unchanged to `avatar.WritePNG` or `avatar.Generate`.

Install the address codec in your application with
`go get github.com/Bithomp/xrpl-go-api/codec/addresscodec`.
Save this example as `main.go` and run `go run main.go > avatar.png`.

```go
package main

import (
    "bytes"
    "fmt"
    "log"
    "os"

    "github.com/Bithomp/avatar-go/avatar"
    "github.com/Bithomp/xrpl-go-api/codec/addresscodec"
)

func main() {
    const rAddress = "rMxCKbEDwqr76QuheSUMdEGf4B9xJ8m5De"
    // nil omits the destination tag. false selects mainnet.
    xAddress := addresscodec.ClassicAddressToXAddress(rAddress, nil, false)
    if xAddress == "" {
        log.Fatal("invalid classic address")
    }
    var buf bytes.Buffer
    if err := avatar.WritePNG(&buf, xAddress); err != nil {
        log.Fatal(err)
    }
    fmt.Println("PNG bytes:", buf.Len())
}
```

The resulting X-address is `XVdiazNJ3wJ9PEGv9XyDVAX8jSqFWA8X5Vcc3mMtNTgG2og`.
Passing the classic address directly would generate a different avatar.

## Command line

Run from the repository root with a nonempty string and an output path.

```sh
go run ./cmd/avatar 9dddff8f-be81-4c27-80c8-099327865f3f example.png
```

To build a standalone executable and use a string containing spaces, run

```sh
go build -o bin/avatar ./cmd/avatar
./bin/avatar "hello world" hello.png
```

The parent directory must exist. The command overwrites an existing file
and always writes PNG data.

## Compatibility

Run `go test ./...` to compare decoded pixels with reference images from
`avatar-bithomp` and check CLI behavior. PNG compression and metadata may differ.

## License

avatar-go is licensed under the [Apache License 2.0](LICENSE).

The renderer and figure data are adapted from
[hashicon 0.3.0](third_party/hashicon/README.md) under Apache-2.0.
