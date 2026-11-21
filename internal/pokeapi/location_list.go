package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func (c *Client) ListLocations(pageUrl *string) (LocationArea, error) {
	url := baseURL + "/location-area"

	if pageUrl != nil {
		url = *pageUrl
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationArea{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationArea{}, err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 && res.StatusCode > 300 {
		return LocationArea{}, fmt.Errorf("Non-Successful Status Code - %d, Status - %s", res.StatusCode, res.Status)
	}
	dec := json.NewDecoder(res.Body)

	var locationAreaResults LocationArea
	err = dec.Decode(&locationAreaResults)

	return locationAreaResults, nil
}
