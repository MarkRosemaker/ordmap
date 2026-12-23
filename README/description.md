---
logo:
    alt: 'ordmap logo: a gopher holding a map, surrounded by keys'
    source: logo.jpg
    width: 300
---

`ordmap` is a Go package with a map that keeps its keys in the order they were added. It is primarily designed for
[JSON v2](https://pkg.go.dev/encoding/json/v2) marshalling and unmarshalling.

It is for Go programs that read a JSON file, change it and write it back: with a plain map, the members come out in
another order than the one they had, and the diff shows changes nobody made. With an ordered map they stay where they
were. It also helps wherever else order matters, such as when maintaining a sequence of operations.
