package pokeapi 

import (
	"io"
	"net/http"
	"encoding/json"
)


func (c *Client) GetData(pageUrl *string)(locationArea, error) {

	url := baseURL + "/location-area"
	if pageUrl != nil {
		url = *pageUrl
	}

	req, err := http.NewRequest("GET", url , nil)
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

	var location locationArea
	if err := json.Unmarshal(body, &location); err != nil {
		return locationArea{}, err
	}

	return location, nil
}
