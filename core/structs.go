package core

type Item struct {
	Name     string `json:"name"`
	Cat      string `json:"category"`
	Required bool   `json:"required"`
	Stored   bool   `json:"stored"`
	Icon     string `json:"icon"`
	Needs    string `json:"needs"`
}

type Inventory struct {
	Cats  []string `json:"categories"`
	Limit int      `json:"limit"`
	Items []Item   `json:"items"`
}
