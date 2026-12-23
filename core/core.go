// Package core holds the inventory rules and file formats.
package core

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

func (v *Inventory) AddCat(c string) {
	if c = clean(c); c == "" {
		return
	}
	for _, x := range v.Cats {
		if strings.EqualFold(x, c) {
			return
		}
	}
	v.Cats = append(v.Cats, c)
}

// Unmet lists active items whose linked item is missing or stored.
func (v Inventory) Unmet() (out []string) {
	have := map[string]bool{}
	for _, it := range v.Items {
		if !it.Stored {
			have[it.Name] = true
		}
	}
	for _, it := range v.Items {
		if !it.Stored && it.Needs != "" && !have[it.Needs] {
			out = append(out, it.Name+" needs "+it.Needs)
		}
	}
	return
}

func (v Inventory) Count() (n int) {
	for _, it := range v.Items {
		if !it.Stored {
			n++
		}
	}
	return
}

func clean(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	}, s))
}

func (v *Inventory) Add(name, cat string) error {
	if name = clean(name); name == "" {
		return errors.New("Type an item name")
	}
	if v.Count() >= v.Limit {
		return fmt.Errorf("Limit of %d reached. Store or remove something first", v.Limit)
	}
	v.Items = append(v.Items, Item{Name: name, Cat: cat})
	return nil
}
