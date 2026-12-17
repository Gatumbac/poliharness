package inventory

import (
	"encoding/json"
	"io"
)

type Stock map[string]int

func (s Stock) Set(item string, quantity int) bool {
	if quantity < 0 {
		return false
	}
	s[item] = quantity
	return true
}

func (s Stock) Save(w io.Writer) error {
	encoder := json.NewEncoder(w)
	return encoder.Encode(s)
}

func Start() Stock { return Stock{} }
