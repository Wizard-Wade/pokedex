package Commands

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

func GetMap(cfg *Config) error {
	res, err := http.Get("https://pokeapi.co/api/v2/location-area/")
	if err != nil {
		log.Fatal(err)
	}

	body, err := io.ReadAll(res.Body)
	defer res.Body.Close()
	if res.StatusCode > 299 {
		log.Fatalf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
	}
	if err != nil {
		log.Fatal(err)
	}

	locationsResp := RespLocation{}
	err = json.Unmarshal(body, &locationsResp)

	for _, response := range locationsResp.Results {
		fmt.Println(response.Name)
	}

	fmt.Println(locationsResp.Next)
	fmt.Println(locationsResp.Previous)

	return nil
}

type RespLocation struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}
