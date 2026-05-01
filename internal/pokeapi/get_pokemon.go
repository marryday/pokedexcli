package pokeapi

import "fmt"

func (c *Client) getPokemon(name string) {
	url := baseURL + "/pokemon" + name

	if val, ok := c.cache.Get(url); ok {
		fmt.Println(string(val))
	}
}
