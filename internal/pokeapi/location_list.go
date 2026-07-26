package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
)

func (c *Client) GetLocations(pageUrl *string) (RespLocation, error) {
	var data []byte

	if olddata, ok := c.Cache.Get(*pageUrl); ok {
		fmt.Print("Found in Cache!\n")
		data = olddata
	} else {
		fmt.Println("Fetching Data!")
		res, err := c.Client.Get(*pageUrl)
		if err != nil {
			return RespLocation{}, err
		}

		body, err := io.ReadAll(res.Body)
		defer res.Body.Close()
		if res.StatusCode > 299 {
			err := fmt.Errorf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
			return RespLocation{}, err
		}
		if err != nil {
			return RespLocation{}, err
		}
		data = body

		c.Cache.Add(*pageUrl, data)
	}

	locationsResp := RespLocation{}
	err := json.Unmarshal(data, &locationsResp)
	if err != nil {
		return RespLocation{}, err
	}

	return locationsResp, nil
}
