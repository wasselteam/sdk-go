"""Add a pre-runtime allocator for the Wasmtime Preview 1 reactor adapter."""

import re
import sys

# Reserve the two pages just below the Go linker's -D (data start) address.
# The adapter needs its stack and state before Go can service cabi_realloc.
# memory.grow outside Go is unsafe: Go's heap grows into those same pages.
PAGE = 65536
BASE = 32 * PAGE
END = BASE + 2 * PAGE


def main():
    if sys.argv[1:] == ["--data-start"]:
        print(END)
        return

    # Check that the Go linker hasn't placed any read-only data in the gap.
    # wasm-tools print emits active segments with literal byte escapes.
    data = re.compile(r'  \(data \(;\d+;\) \(i32.const (\d+)\) "(.*)"\)$')
    for line in sys.stdin:
        if line.startswith("  (data "):
            segment = data.fullmatch(line.rstrip())
            if not segment:
                sys.exit("unsupported Go data segment")
            start = int(segment[1])
            if start < END:
                length = len(re.sub(r"\\(?:[0-9a-f]{2}|.)", ".", segment[2]))
                if start + length > BASE:
                    sys.exit("Go data overlaps reserved WASI adapter pages")
        if line.rstrip() == ")":
            break
        sys.stdout.write(line)
    else:
        sys.exit("expected a core WebAssembly module")

    # wit-component recognizes this export specifically for adapter allocation.
    # Limit it to two fresh, page-sized allocations. Guest allocations continue
    # to use the normal Go-managed cabi_realloc.
    print(f"""
  (global $next (mut i32) (i32.const {BASE}))
  (func (export "cabi_realloc_adapter") (param i32 i32 i32 i32) (result i32)
    (if (i32.or (local.get 0) (local.get 1)) (then unreachable))
    (if (i32.ne (local.get 3) (i32.const {PAGE})) (then unreachable))
    (if (i32.ge_u (global.get $next) (i32.const {END})) (then unreachable))
    global.get $next
    (global.set $next (i32.add (global.get $next) (i32.const {PAGE}))))
)""")


if __name__ == "__main__":
    main()
