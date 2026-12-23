package ordmap_test

import (
	"encoding/json/v2"
	"fmt"

	"github.com/MarkRosemaker/ordmap"
)

func Example() {
	var prices ordmap.OrderedMap[string, int]
	if err := json.Unmarshal([]byte(`{"tea":3,"coffee":4}`), &prices); err != nil {
		panic(err)
	}

	prices.Set("cake", 5)
	fmt.Println(len(prices), prices["coffee"].V)

	for name, price := range prices.ByIndex() {
		fmt.Println(name, price)
	}

	res, err := json.Marshal(prices)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(res))
	// Output:
	// 3 4
	// tea 3
	// coffee 4
	// cake 5
	// {"tea":3,"coffee":4,"cake":5}
}
