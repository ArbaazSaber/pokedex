package pokeapi

type LocationArea struct {
	Count               int     `json:"count"`
	NextLocationURL     *string `json:"next"`
	PreviousLocationURL *string `json:"previous"`
	Results             []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}
