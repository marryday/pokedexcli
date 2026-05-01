package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetLocationArea(name string) (Location, error) {
	url := baseURL + "/location-area/" + name

	if val, ok := c.cache.Get(url); ok {
		locationAreaResp := Location{}
		err := json.Unmarshal(val, &locationAreaResp)
		if err != nil {
			return Location{}, err
		}
		return locationAreaResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Location{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Location{}, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return Location{}, err
	}

	locationAreaResp := Location{}
	err = json.Unmarshal(data, &locationAreaResp)
	if err != nil {
		return Location{}, err
	}
	c.cache.Add(url, data)
	return locationAreaResp, nil
}
