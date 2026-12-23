package core

var Essentials = []string{"hygiene", "clothes", "entertainment"}

func Default() Inventory {
	return Inventory{Limit: 100, Cats: []string{"hygiene", "clothes", "entertainment", "tech", "home", "other"}, Items: []Item{
		{Name: "Toothbrush and paste", Cat: "hygiene", Required: true, Icon: "\uf043", Needs: ""},
		{Name: "Soap", Cat: "hygiene", Required: true, Icon: "\uf043", Needs: ""},
		{Name: "Deodorant", Cat: "hygiene", Required: true, Icon: "\uf043", Needs: ""},
		{Name: "Shoes (pair)", Cat: "clothes", Required: true, Icon: "\uf02b", Needs: ""},
		{Name: "Underwear set", Cat: "clothes", Required: true, Icon: "\uf02b", Needs: ""},
		{Name: "Jacket", Cat: "clothes", Required: true, Icon: "\uf02b", Needs: ""},
		{Name: "Book or e-reader", Cat: "entertainment", Required: true, Icon: "\uf02d", Needs: ""},
		{Name: "Laptop", Cat: "tech", Required: true, Icon: "\uf109", Needs: "Charger"},
		{Name: "Charger", Cat: "tech", Required: true, Icon: "\uf1e6", Needs: ""},
	}}
}
