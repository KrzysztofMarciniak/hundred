package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func (v Inventory) TOON() string {
	var b strings.Builder
	q := make([]string, len(v.Cats))
	for i, c := range v.Cats {
		q[i] = strconv.Quote(c)
	}
	fmt.Fprintf(&b, "limit: %d\ncategories[%d]: %s\nitems[%d]{name,category,required,stored,icon,needs}:\n", v.Limit, len(q), strings.Join(q, ","), len(v.Items))
	for _, it := range v.Items {
		fmt.Fprintf(&b, "  %s,%s,%t,%t,%s,%s\n", strconv.Quote(it.Name), strconv.Quote(it.Cat), it.Required, it.Stored, strconv.Quote(it.Icon), strconv.Quote(it.Needs))
	}
	return b.String()
}

func fields(line string) (out []string, err error) {
	for {
		q, err := strconv.QuotedPrefix(line)
		var f string
		if err == nil {
			f, _ = strconv.Unquote(q)
			line = line[len(q):]
		} else {
			i := strings.IndexByte(line, ',')
			if i < 0 {
				i = len(line)
			}
			f, line = line[:i], line[i:]
		}
		out = append(out, f)
		if line == "" {
			return out, nil
		}
		if line[0] != ',' {
			return nil, errors.New("bad TOON row")
		}
		line = line[1:]
	}
}

// Parse reads JSON, or the TOON layout written by TOON.
func Parse(s string) (v Inventory, err error) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "{") {
		err = json.Unmarshal([]byte(s), &v)
	} else {
		for _, line := range strings.Split(s, "\n") {
			line = strings.TrimSpace(line)
			switch {
			case line == "" || strings.HasPrefix(line, "items["):
			case strings.HasPrefix(line, "limit:"):
				v.Limit, err = strconv.Atoi(strings.TrimSpace(line[6:]))
			case strings.HasPrefix(line, "categories["):
				_, rest, _ := strings.Cut(line, ": ")
				if rest != "" {
					v.Cats, err = fields(rest)
				}
			default:
				f, e := fields(line)
				if e != nil || (len(f) != 4 && len(f) != 6) {
					return v, errors.New("bad TOON row: " + line)
				}
				f = append(f, "", "")
				v.Items = append(v.Items, Item{f[0], f[1], f[2] == "true", f[3] == "true", f[4], f[5]})
			}
			if err != nil {
				return
			}
		}
	}
	if err == nil && v.Limit < 1 {
		err = errors.New("file has no valid limit")
	}
	for _, it := range v.Items {
		v.AddCat(it.Cat)
	}
	return
}
