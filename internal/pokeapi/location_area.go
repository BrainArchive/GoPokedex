package pokeapi

import (
	"encoding/json"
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

func (c *Client) GetLocationInfo(pageUrl *string) (LocationInfo, error) {
	return LocationInfo{}, nil
}
