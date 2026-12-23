package ordmap_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"iter"

	"github.com/MarkRosemaker/ordmap"
)

type Menu map[string]*Dish

type Dish struct {
	Price int `json:"price"`

	idx int // its place in a Menu
}

func getDishIndex(d *Dish) int          { return d.idx }
func setDishIndex(d *Dish, i int) *Dish { d.idx = i; return d }

func (m Menu) ByIndex() iter.Seq2[string, *Dish] { return ordmap.ByIndex(m, getDishIndex) }
func (m Menu) Sort()                             { ordmap.Sort(m, setDishIndex) }

func (m *Menu) Set(name string, d *Dish) { ordmap.Set(m, name, d, getDishIndex, setDishIndex) }

func (m *Menu) MarshalJSONTo(enc *jsontext.Encoder) error { return ordmap.MarshalJSONTo(m, enc) }

func (m *Menu) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return ordmap.UnmarshalJSONFrom(m, dec, setDishIndex)
}

// A map of your own, whose values keep their index themselves.
func Example_customMap() {
	var menu Menu
	if err := json.Unmarshal([]byte(`{"tea":{"price":3},"coffee":{"price":4}}`), &menu); err != nil {
		panic(err)
	}

	menu.Set("cake", &Dish{Price: 5})
	fmt.Println(menu["coffee"].Price)

	menu.Sort()

	for name := range menu.ByIndex() {
		fmt.Println(name)
	}
	// Output:
	// 4
	// cake
	// coffee
	// tea
}
