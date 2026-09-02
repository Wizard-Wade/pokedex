package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
)

func (c *Client) GetLocations(pageUrl *string) ([]byte, error) {
	if data, ok := c.Cache.Get(*pageUrl); ok {
		return data, nil
	}

	res, err := c.Client.Get(*pageUrl)
	if err != nil {
		return make([]byte, 0), err
	}

	body, err := io.ReadAll(res.Body)
	defer res.Body.Close()
	if res.StatusCode > 299 {
		err := fmt.Errorf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
		return make([]byte, 0), err
	}
	if err != nil {
		return make([]byte, 0), err
	}

	c.Cache.Add(*pageUrl, body)

	return body, nil
}

func (c *Client) UnpackLocations(data []byte) (RespLocation, error) {

	locationsResp := RespLocation{}
	err := json.Unmarshal(data, &locationsResp)
	if err != nil {
		return RespLocation{}, err
	}

	return locationsResp, nil
}

func (c *Client) GetLocationDetails(data []byte) (RespAreaData, error) {

	areaResp := RespAreaData{}
	err := json.Unmarshal(data, &areaResp)
	if err != nil {
		return RespAreaData{}, err
	}

	return areaResp, nil
}
