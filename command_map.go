package main

import (
	"fmt"
)

func commandMapNext(config *config, params []string) error {
	return getLocations(config.nextLocationsURL, config)
}

func commandMapBack(config *config, params []string) error {
	return getLocations(config.prevLocationsURL, config)
}

func getLocations(url *string, cfg *config) error {
	locationsResp, err := cfg.pokeapiClient.ListLocations(url)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = locationsResp.Next
	cfg.prevLocationsURL = locationsResp.Previous

	for _, loc := range locationsResp.Results {
		fmt.Println(loc.Name)
	}

	return nil
}
