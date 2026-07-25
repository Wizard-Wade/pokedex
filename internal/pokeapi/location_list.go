package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func GetLocations(pageUrl *string) (RespLocation, error) {
	res, err := http.Get(*pageUrl)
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

	locationsResp := RespLocation{}
	err = json.Unmarshal(body, &locationsResp)
	if err != nil {
		return RespLocation{}, err
	}

	return locationsResp, nil
}
