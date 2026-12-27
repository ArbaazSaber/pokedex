package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func (c *Client) ListLocations(pageUrl *string) (LocationArea, error) {
	url := baseURL + "/location-area"

	var locationAreaResults LocationArea

	if pageUrl != nil {
		val, ok := c.cache.Get(*pageUrl)
		if ok {
			fmt.Println("Cache Hit!")
			err := json.Unmarshal(val, &locationAreaResults)
			if err != nil {
				return LocationArea{}, err
			}
			return locationAreaResults, nil
		}
		fmt.Println("Cache Miss!")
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

	err = dec.Decode(&locationAreaResults)

	if err != nil {
		return LocationArea{}, err
	}

	marshalledJson, err := json.Marshal(locationAreaResults)
	if err != nil {
		return LocationArea{}, err
	}

	c.cache.Add(url, marshalledJson)

	return locationAreaResults, nil
}
