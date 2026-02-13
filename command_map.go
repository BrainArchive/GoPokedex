package main

import (
	"errors"
	"fmt"
)


func commandMap(cfg *config) error {
	locationArea, err := cfg.client.GetData(cfg.nextLocationUrl)
	if err != nil {
		return err
	}

	cfg.nextLocationUrl = locationArea.Next
	cfg.prevLocationUrl = locationArea.Previous

	for _, location := range locationArea.Results {
		fmt.Println(location.Name)
	}

	return nil
}


func commandBmap(cfg *config) error {
	if cfg.prevLocationUrl == nil {
		return errors.New("you're on the first page")
	}

	locationArea, err := cfg.client.GetData(cfg.prevLocationUrl)
	if err != nil {
		return err
	}

	cfg.nextLocationUrl = locationArea.Next
	cfg.prevLocationUrl = locationArea.Previous

	for _, location := range locationArea.Results {
		fmt.Println(location.Name)
	}

	return nil
}