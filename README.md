[![Go Reference](https://pkg.go.dev/badge/github.com/jaypipes/gtrace.svg)](https://pkg.go.dev/github.com/jaypipes/gtrace)

`gtrace` is a Go library providing super-simple thread-safe profiling for
performance and timing metrics of Go code.

# Usage

Simply import the `github.com/jaypipes/gtrace` package in the Go code you wish
to profile and instantiate a new `gtrace.Trace` object by calling
`gtrace.New()`.

The `gtrace.Trace` object is thread-safe and it is perfectly reasonable to
declare a package-scoped variable:

`examples/main.go`

```go
package main

import (
    "github.com/jaypipes/gtrace"
)

var (
    trace = gtrace.New()
)
```

To profile a particular section (or "span") of code, call
`gtrace.Trace.Start()`, passing in the identifier of the span. When that
section of profiled code completes, call the `gtrace.Trace.End()` function,
again passing in the span identifier.

Best practice is to use a `defer gtrace.Trace.End()` immediately after calling
`gtrace.Start()` if the scope of the code span is a single function.


```go
func createMatrix() map[int][]int {
    trace.Start("createMatrix")
    defer trace.End("createMatrix")

    nrows := 100 * 1000
    ncols := 10
    rows := make(map[int][]int, nrows)
    for x := range nrows {
        row := make([]int, ncols)
        for y := range ncols {
            row[y] = y + x
        }
        rows[x] = row
    }
    return rows
}
```

when you've instrumented whatever code spans you want to profile, to get a
printed summary of the trace, simply call `gtrace.Trace.PrintSummary()`:

```
func main() {
    matrix := createMatrix()
    trace.PrintSummary()
}
```

Example output:

```
Trace summary:
+-------+--------------+--------------+-----------+-----------+----------+------------+----------+
| INDEX |     SPAN     |   ELAPSED    | TIME RANK | START MEM | END MEM  |  +/- MEM   | MEM RANK |
+-------+--------------+--------------+-----------+-----------+----------+------------+----------+
|     0 | createMatrix | 24.894554ms  |         2 | 398.7 KiB | 13.0 MiB | ▲ 12.6 MiB |        1 |
|     1 | sleep        | 2.000394563s |         1 | 13.0 MiB  | 13.0 MiB | ▲ 688 B    |        2 |
+-------+--------------+--------------+-----------+-----------+----------+------------+----------+
```
