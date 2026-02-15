package pokeapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

func (c *Client) GetData(pageUrl *string) (locationArea, error) {

	url := baseURL + "/location-area"
	if pageUrl != nil {
		url = *pageUrl
	}

	if val, ok := c.cache.Get(url); ok {
		var location locationArea
		if err := json.Unmarshal(val, &location); err != nil {
			return locationArea{}, err
		}
		return location, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return locationArea{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return locationArea{}, err
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return locationArea{}, err
	}

	c.cache.Add(url, body)

	var location locationArea
	if err := json.Unmarshal(body, &location); err != nil {
		return locationArea{}, err
	}
	return location, nil
}

func (c *Client) GetLocationInfo(location *string) (LocationInfo, error) {
	if location == nil {
		return LocationInfo{}, errors.New("no location to explore")
	}

	url := baseURL + "/location-area" + "/" + *location

	if val, ok := c.cache.Get(url); ok {
		var locationInfo LocationInfo
		if err := json.Unmarshal(val, &locationInfo); err != nil {
			return LocationInfo{}, err
		}
		return locationInfo, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationInfo{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationInfo{}, err
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationInfo{}, err
	}

	c.cache.Add(url, body)

	var locationInfo LocationInfo
	if err := json.Unmarshal(body, &locationInfo); err != nil {
		return LocationInfo{}, err
	}
	return locationInfo, nil
}
