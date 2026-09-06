package pokeapi

import (
	"encoding/json"
)

func unpackLocations(data []byte) (RespLocation, error) {

	locationsResp := RespLocation{}
	err := json.Unmarshal(data, &locationsResp)
	if err != nil {
		return RespLocation{}, err
	}

	return locationsResp, nil
}

func (c *Client) GetLocationList(pageUrl *string) (RespLocation, error) {
	data, err := c.Get(pageUrl)
	if err != nil {
		return RespLocation{}, err
	}

	locations, err := unpackLocations(data)
	if err != nil {
		return RespLocation{}, err
	}
	return locations, nil
}

func (c *Client) GetLocationDetails(pageUrl *string) (RespAreaData, error) {
	data, err := c.Get(pageUrl)
	if err != nil {
		return RespAreaData{}, err
	}

	locationDetails, err := unpackLocationDetails(data)
	if err != nil {
		return RespAreaData{}, err
	}
	return locationDetails, nil
}

func unpackLocationDetails(data []byte) (RespAreaData, error) {
	areaResp := RespAreaData{}
	err := json.Unmarshal(data, &areaResp)
	if err != nil {
		return RespAreaData{}, err
	}

	return areaResp, nil
}
