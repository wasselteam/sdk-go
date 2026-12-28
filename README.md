# Wassel Go guest SDK

Register one synchronous handler at initialization. The Wassel transport
supplies UTF-8 method, path and body strings and handles async WASI HTTP 0.3.

```go
package main

import "github.com/wasselteam/sdk-go"

func init() {
    wassel.Handle(func(req wassel.Request) wassel.Response {
        return wassel.Response{Status: 200, ContentType: "text/plain", Body: req.Path}
    })
}

func main() {}
```

`wassel.Query("SELECT name FROM article_item WHERE id = $1::integer", "1")`
returns `([]wassel.Row, error)`. A row is a slice of `*string` in column
order. A nil cell represents SQL NULL. Query needs the host; for native unit
tests, pass a query function into your application and substitute a fixture.

## Building

Use a local module replacement for `github.com/wasselteam/sdk-go`. Compile the
application with `GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared`
and the data address described below.
The reactor runs `init` but does not call `main`. The SDK binds the canonical
ABI of `wassel:guest/application@0.1.0` and `wassel:database/sql@0.1.0` directly.
It assumes one active request per instance and retains result buffers through
the canonical post-return call.

Use Go 1.27.2 and the `article` branch of
[sdk-rust](https://github.com/wasselteam/sdk-rust/tree/article/p3) for
the WIT and the transport. From the Go application directory, set `sdk` to
the absolute path of this checkout and `p3` to that of `sdk-rust/p3`.
Install the Rust `wasm32-unknown-unknown` target first.

```bash
set -euo pipefail
go mod edit -replace="github.com/wasselteam/sdk-go=$sdk"
go mod tidy
adapter=wasi_snapshot_preview1.reactor.wasm
curl -fsSLO "https://github.com/bytecodealliance/wasmtime/releases/download/v52.0.0/$adapter"
echo "f3040b20214490680e9c4b9ddd1e7650ad66aa0a550062cfd9a161e43dd11772  $adapter" | sha256sum -c -
GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared \
  -ldflags="-s -w -D $(python3 "$sdk/adapter.py" --data-start)" -o core.wasm .
wasm-tools print core.wasm | python3 "$sdk/adapter.py" |
  wasm-tools component embed "$p3/guest-wit" --world guest -o embedded.wasm
wasm-tools component new embedded.wasm --adapt "wasi_snapshot_preview1=$adapter" -o guest.wasm
"$p3/link.sh" guest.wasm plugin.wasm
```

`plugin.wasm` exports `wasi:http/handler@0.3.0`. The host must provide WASI
0.2 runtime services and the SQL import.

The Wasmtime 52.0.0 adapter allocates its stack and state before Go can
serve a call to `cabi_realloc`. Its allocator must also stay clear of Go's
growing heap. The build passes `-ldflags="-s -w -D $(python3 "$sdk/adapter.py" --data-start)"`
to Go and pipes `wasm-tools print` through `python3 "$sdk/adapter.py"`
before embedding the world. The script checks for overlap with static data
and adds `cabi_realloc_adapter` for two reserved 64 KiB pages. If the
application's read-only data outgrows this layout, increase `BASE` in
`adapter.py` and rebuild. This step requires Python 3 and wasm-tools 1.264.0.
