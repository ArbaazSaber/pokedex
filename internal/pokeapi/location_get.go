package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetLocation(location string) (LocationAreaDetail, error) {
	var locationArea LocationAreaDetail

	cachedLocation, ok := c.cache.Get(location)

	if ok {
		fmt.Println("CACHE HIT!!!")
		err := json.Unmarshal(cachedLocation, &locationArea)

		if err != nil {
			return LocationAreaDetail{}, err
		}

		return locationArea, nil
	}
	url := baseURL + "/location-area/" + location

	req, err := http.NewRequest("GET", url, nil)

	if err != nil {
		return LocationAreaDetail{}, err
	}

	res, err := c.httpClient.Do(req)

	if err != nil {
		return LocationAreaDetail{}, err
	}

	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 300 {
		return LocationAreaDetail{}, fmt.Errorf("Non-Successful Status Code - %d, Status - %s", res.StatusCode, res.Status)
	}

	resBody, err := io.ReadAll(res.Body)

	err = json.Unmarshal(resBody, &locationArea)

	if err != nil {
		return LocationAreaDetail{}, err
	}

	c.cache.Add(location, resBody)

	return locationArea, nil
}
