//go:build js && wasm

package main

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"slices"
	"strconv"
	"strings"
	"syscall/js"

	"hundred/core"
)

var (
	doc  = js.Global().Get("document")
	inv  = core.Default()
	edit = -1
)

var icons = strings.Fields("\uf02b \uf043 \uf109 \uf10b \uf1e6 \uf025 \uf030 \uf11b \uf001 \uf02d \uf040 \uf0c4 \uf0eb \uf236 \uf0f4 \uf0f5 \uf084 \uf0b1 \uf206 \uf1b2")

func color(cat string) string {
	for i, c := range inv.Cats {
		if c == cat {
			return fmt.Sprintf("hsl(%d 55%% 45%%)", (170+i*137)%360)
		}
	}
	return "gray"
}

func val(id string) string { return el(id).Get("value").String() }

func options(id string, vals []string, blank string) {
	var b strings.Builder
	if blank != "" {
		fmt.Fprintf(&b, `<option value="">%s</option>`, blank)
	}
	for _, v := range vals {
		e := html.EscapeString(v)
		fmt.Fprintf(&b, `<option value="%s">%s</option>`, e, e)
	}
	old := val(id)
	el(id).Set("innerHTML", b.String())
	el(id).Set("value", old)
	if el(id).Get("selectedIndex").Int() < 0 {
		el(id).Set("selectedIndex", 0)
	}
}

func startEdit(i int) {
	edit = i
	it := core.Item{Cat: val("cat"), Icon: icons[0]}
	label := "Add item"
	if i >= 0 {
		it, label = inv.Items[i], "Save item"
	}
	el("name").Set("value", it.Name)
	el("cat").Set("value", it.Cat)
	el("needs").Set("value", it.Needs)
	if r := doc.Call("querySelector", `input[name=icon][value="`+it.Icon+`"]`); !r.IsNull() {
		r.Set("checked", true)
	}
	el("save").Set("textContent", label)
	el("cancel").Set("hidden", i < 0)
}

func el(id string) js.Value { return doc.Call("getElementById", id) }
func say(s string)          { el("msg").Set("textContent", s) }

// Cookies hold ~4KB each, so the gzipped data is split into chunks.
const chunk = 3500

func cookies() map[string]string {
	m := map[string]string{}
	for _, c := range strings.Split(doc.Get("cookie").String(), "; ") {
		k, v, _ := strings.Cut(c, "=")
		m[k] = v
	}
	return m
}

func setCookie(k, v string, age int) {
	doc.Set("cookie", fmt.Sprintf("%s=%s; max-age=%d; path=/; SameSite=Lax", k, v, age))
}

func save() {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	json.NewEncoder(z).Encode(inv)
	z.Close()
	s := base64.RawURLEncoding.EncodeToString(b.Bytes())
	if len(s) > chunk*4 {
		say("Too big for cookies. Export a file to keep your changes.")
		return
	}
	for i := 0; i < 4; i++ {
		part := ""
		if i*chunk < len(s) {
			part = s[i*chunk : min(len(s), (i+1)*chunk)]
		}
		age := 31536000
		if part == "" {
			age = 0
		}
		setCookie("h"+strconv.Itoa(i), part, age)
	}
}

func load() {
	m, s := cookies(), ""
	for i := 0; i < 4; i++ {
		s += m["h"+strconv.Itoa(i)]
	}
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil || s == "" {
		return
	}
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return
	}
	data, err := io.ReadAll(z)
	if err != nil {
		return
	}
	if v, err := core.Parse(string(data)); err == nil {
		inv = v
	}
}

func render() {
	var grid, list, chips strings.Builder
	have, names := map[string]bool{}, []string{}
	cells := 0
	for _, cat := range inv.Cats {
		n := 0
		for i, it := range inv.Items {
			if it.Cat != cat {
				continue
			}
			names = append(names, it.Name)
			name, icon := html.EscapeString(it.Name), html.EscapeString(it.Icon)
			if !it.Stored {
				fmt.Fprintf(&grid, `<i style="background:%s;color:#fff" title="%s">%s</i>`, color(cat), name, icon)
				have[cat], cells, n = true, cells+1, n+1
			}
			q := strings.ToLower(val("search"))
			if !strings.Contains(strings.ToLower(it.Name+" "+cat), q) {
				continue
			}
			star, store, note := "☆", "Store", html.EscapeString(cat)
			if it.Required {
				star = "★"
			}
			if it.Stored {
				store, note = "Use", note+", stored"
			}
			if it.Needs != "" {
				note += ", needs " + html.EscapeString(it.Needs)
			}
			fmt.Fprintf(&list, `<li class="%t"><b style="color:%s">%s</b><span>%s<small>%s</small></span>`, it.Stored, color(cat), icon, name, note)
			for _, a := range [][2]string{{"req", star}, {"edit", "Edit"}, {"store", store}, {"del", "Remove"}} {
				fmt.Fprintf(&list, `<button data-a="%s" data-i="%d">%s</button>`, a[0], i, a[1])
			}
			list.WriteString("</li>")
		}
		fmt.Fprintf(&chips, `<button data-c="%s" title="Remove category" style="border-color:%s">%s %d ×</button>`, html.EscapeString(cat), color(cat), html.EscapeString(cat), n)
	}
	for ; cells < inv.Limit; cells++ {
		grid.WriteString("<i></i>")
	}
	warn := inv.Unmet()
	for _, c := range core.Essentials {
		if !have[c] {
			warn = append(warn, "No "+c+" item")
		}
	}
	options("cat", inv.Cats, "")
	options("needs", names, "Needs nothing")
	el("grid").Set("innerHTML", grid.String())
	el("list").Set("innerHTML", list.String())
	el("chips").Set("innerHTML", chips.String())
	el("count").Set("textContent", fmt.Sprintf("%d of %d, %d left", inv.Count(), inv.Limit, inv.Limit-inv.Count()))
	el("bar").Set("max", inv.Limit)
	el("bar").Set("value", inv.Count())
	el("limit").Set("value", inv.Limit)
	el("warn").Set("textContent", strings.Join(warn, ". "))
}

func commit() { say(""); save(); render() }

func on(id, event string, f func(e js.Value)) {
	el(id).Call("addEventListener", event, js.FuncOf(func(_ js.Value, a []js.Value) any {
		f(a[0])
		return nil
	}))
}

func download(name, data string) {
	a := doc.Call("createElement", "a")
	a.Set("href", "data:text/plain;charset=utf-8,"+js.Global().Call("encodeURIComponent", data).String())
	a.Set("download", name)
	a.Call("click")
}

func main() {
	load()
	var p strings.Builder
	for i, ic := range icons {
		c := ""
		if i == 0 {
			c = "checked"
		}
		fmt.Fprintf(&p, `<label><input type="radio" name="icon" value="%s" aria-label="Icon %d" %s><span>%s</span></label>`, ic, i+1, c, ic)
	}
	el("icons").Set("innerHTML", p.String())
	on("add", "submit", func(e js.Value) {
		e.Call("preventDefault")
		icon := doc.Call("querySelector", "input[name=icon]:checked").Get("value").String()
		i := edit
		if i < 0 {
			if err := inv.Add(val("name"), val("cat")); err != nil {
				say(err.Error())
				return
			}
			i = len(inv.Items) - 1
		}
		it := &inv.Items[i]
		old, name := it.Name, strings.TrimSpace(val("name"))
		if name == "" {
			say("Type an item name")
			return
		}
		it.Name, it.Cat, it.Icon, it.Needs = name, val("cat"), icon, val("needs")
		if it.Needs == old || it.Needs == name {
			it.Needs = ""
		}
		for j := range inv.Items {
			if inv.Items[j].Needs == old {
				inv.Items[j].Needs = name
			}
		}
		startEdit(-1)
		commit()
	})
	on("cancel", "click", func(js.Value) { startEdit(-1) })
	on("search", "input", func(js.Value) { render() })
	on("newcat", "submit", func(e js.Value) {
		e.Call("preventDefault")
		inv.AddCat(val("catname"))
		el("catname").Set("value", "")
		commit()
	})
	on("chips", "click", func(e js.Value) {
		c := e.Get("target").Get("dataset").Get("c")
		if c.IsUndefined() {
			return
		}
		for _, it := range inv.Items {
			if it.Cat == c.String() {
				say("Category in use. Move its items first.")
				return
			}
		}
		if len(inv.Cats) > 1 {
			inv.Cats = slices.DeleteFunc(inv.Cats, func(x string) bool { return x == c.String() })
			commit()
		}
	})
	on("limit", "change", func(js.Value) {
		if n, err := strconv.Atoi(el("limit").Get("value").String()); err == nil && n > 0 && n <= 1000 {
			inv.Limit = n
		}
		commit()
	})
	on("list", "click", func(e js.Value) {
		d := e.Get("target").Get("dataset")
		if d.Get("a").IsUndefined() {
			return
		}
		i, err := strconv.Atoi(d.Get("i").String())
		if err != nil || i >= len(inv.Items) {
			return
		}
		it := &inv.Items[i]
		switch d.Get("a").String() {
		case "edit":
			startEdit(i)
			el("name").Call("focus")
			return
		case "req":
			it.Required = !it.Required
		case "store":
			if it.Stored && inv.Count() >= inv.Limit {
				say("No room. Store or remove something first.")
				return
			}
			it.Stored = !it.Stored
		case "del":
			if it.Required {
				say("Required item. Unstar it before removing.")
				return
			}
			inv.Items = append(inv.Items[:i], inv.Items[i+1:]...)
		}
		startEdit(-1)
		commit()
	})
	on("json", "click", func(js.Value) {
		b, _ := json.MarshalIndent(inv, "", "  ")
		download("hundred.json", string(b))
	})
	on("toon", "click", func(js.Value) { download("hundred.toon", inv.TOON()) })
	on("file", "change", func(js.Value) {
		files := el("file").Get("files")
		if files.Length() == 0 {
			return
		}
		var done js.Func
		done = js.FuncOf(func(_ js.Value, a []js.Value) any {
			defer done.Release()
			v, err := core.Parse(a[0].String())
			if err != nil {
				say("Import failed: " + err.Error())
				return nil
			}
			inv = v
			startEdit(-1)
			el("file").Set("value", "")
			commit()
			return nil
		})
		files.Index(0).Call("text").Call("then", done)
	})
	render()
	select {}
}
