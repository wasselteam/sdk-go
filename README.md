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

The article supplement's `plugins/go/build.sh` pins Go 1.27.2, embeds
the `guest` world from `supplement/wit`, and attaches Wasmtime's Preview 1
reactor adapter for the standard Go runtime. The host must provide WASI 0.2
runtime services and the SQL import. `supplement/link.sh` composes the guest
with the transport to export `wasi:http/handler@0.3.0`.

The Wasmtime 52.0.0 adapter allocates its stack and state before Go can
serve a call to `cabi_realloc`. Its allocator must also stay clear of Go's
growing heap. The build passes `-ldflags="-s -w -D $(python3 "$sdk/adapter.py" --data-start)"`
to Go and pipes `wasm-tools print` through `python3 "$sdk/adapter.py"`
before embedding the world. The script checks for overlap with static data
and adds `cabi_realloc_adapter` for two reserved 64 KiB pages. If the
application's read-only data outgrows this layout, increase `BASE` in
`adapter.py` and rebuild. This step requires Python 3 and wasm-tools 1.264.0.
