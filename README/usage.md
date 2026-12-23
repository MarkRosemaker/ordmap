To install the library, use the following command:

```shell
go get github.com/MarkRosemaker/ordmap
```


### Using The Pre-Defined Ordered Map

An ordered map type is already defined for you. You only need to specify the key and value types:

```go
package main

import (
	"encoding/json/v2"
	"fmt"

	"github.com/MarkRosemaker/ordmap"
)

func main() {
	var prices ordmap.OrderedMap[string, int]
	if err := json.Unmarshal([]byte(`{"tea":3,"coffee":4}`), &prices); err != nil {
		panic(err)
	}

	prices.Set("cake", 5)
	fmt.Println(len(prices), prices["coffee"].V) // 3 4

	for name, price := range prices.ByIndex() {
		fmt.Println(name, price) // tea 3, then coffee 4, then cake 5
	}

	res, err := json.Marshal(prices)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(res)) // {"tea":3,"coffee":4,"cake":5}
}
```

`Set` with a key the map already has moves it to the end. `Sort` orders the map by key.

To give the type a name of its own, use an alias:

```go
type MyOrderedMap = ordmap.OrderedMap[string, *MyValue]

type MyValue struct {
	Foo string `json:"foo"`
	Bar int    `json:"bar"`
}
```

### Custom Ordered Map

With an ordered map of your own, the values keep their index themselves, so that `om[key]` is the value and not a
wrapper around it, and the map can have methods of its own. Helper functions define what makes it ordered:

```go
package main

import (
	"encoding/json/jsontext"
	"iter"

	"github.com/MarkRosemaker/ordmap"
)

type MyOrderedMap map[string]*ValueWithIndex

type ValueWithIndex struct {
	Foo string `json:"foo"`
	Bar int    `json:"bar"`

	idx int // to order a map of this type
}

func getIndex(v *ValueWithIndex) int                    { return v.idx }
func setIndex(v *ValueWithIndex, i int) *ValueWithIndex { v.idx = i; return v }

// ByIndex returns a sequence of key-value pairs ordered by index.
func (om MyOrderedMap) ByIndex() iter.Seq2[string, *ValueWithIndex] {
	return ordmap.ByIndex(om, getIndex)
}

// Sort sorts the map by key and sets the indices accordingly.
func (om MyOrderedMap) Sort() {
	ordmap.Sort(om, setIndex)
}

// Set sets a value in the map, adding it at the end of the order.
func (om *MyOrderedMap) Set(key string, v *ValueWithIndex) {
	ordmap.Set(om, key, v, getIndex, setIndex)
}

// MarshalJSONTo marshals the key-value pairs in order.
func (om *MyOrderedMap) MarshalJSONTo(enc *jsontext.Encoder) error {
	return ordmap.MarshalJSONTo(om, enc)
}

// UnmarshalJSONFrom unmarshals the key-value pairs in order and sets the indices.
func (om *MyOrderedMap) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return ordmap.UnmarshalJSONFrom(om, dec, setIndex)
}
```

A nil pointer has nowhere to keep an index, so unmarshalling reports a null among the values as an error.

If you prefer the map values to be non-pointer types, you can adjust the implementation as follows:

```go
type MyOrderedMap map[string]ValueWithIndex

func getIndex(v ValueWithIndex) int                   { return v.idx }
func setIndex(v ValueWithIndex, i int) ValueWithIndex { v.idx = i; return v }

func (om MyOrderedMap) ByIndex() iter.Seq2[string, ValueWithIndex] {
	return ordmap.ByIndex(om, getIndex)
}

func (om *MyOrderedMap) Set(key string, v ValueWithIndex) {
	ordmap.Set(om, key, v, getIndex, setIndex)
}
```

