package tools

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/datumbridge/magento-mcp/internal/magento"
)

const (
	categoryCacheTTL    = 10 * time.Minute
	maxCategoryAlts     = 3
	maxAvailableListing = 20
)

// categoryInfo is one store category, flattened from categoryList.
type categoryInfo struct {
	ID       string
	Name     string
	URLKey   string
	URLPath  string
	Depth    int
	Products int
	Parent   string
}

type categoryCacheEntry struct {
	at   time.Time
	list []categoryInfo
}

var categoryCache = struct {
	sync.Mutex
	m map[string]categoryCacheEntry
}{m: map[string]categoryCacheEntry{}}

func resetCategoryCache() {
	categoryCache.Lock()
	categoryCache.m = map[string]categoryCacheEntry{}
	categoryCache.Unlock()
}

const categoryTreeQuery = `query CategoryTree {
	categoryList {
		id name url_key url_path product_count
		children { id name url_key url_path product_count
			children { id name url_key url_path product_count
				children { id name url_key url_path product_count
					children { id name url_key url_path product_count
						children { id name url_key url_path product_count } } } } }
	}
}`

// loadCategories returns the flattened category tree of the store the client
// points at. Ids differ per store, so the cache is keyed by the store URL.
func loadCategories(client *magento.GraphQLClient) ([]categoryInfo, error) {
	key := client.BaseURL()
	categoryCache.Lock()
	if e, ok := categoryCache.m[key]; ok && time.Since(e.at) < categoryCacheTTL {
		categoryCache.Unlock()
		return e.list, nil
	}
	categoryCache.Unlock()

	c, cancel := ctx()
	defer cancel()
	data, err := client.Query(c, categoryTreeQuery, nil)
	if err != nil {
		return nil, err
	}
	var resp struct {
		CategoryList []map[string]interface{} `json:"categoryList"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("decode categoryList: %w", err)
	}
	var list []categoryInfo
	var walk func(node map[string]interface{}, depth int, parent string)
	walk = func(node map[string]interface{}, depth int, parent string) {
		name, _ := node["name"].(string)
		if depth > 0 {
			list = append(list, categoryInfo{
				ID:       scalarString(node["id"]),
				Name:     name,
				URLKey:   strings.ToLower(strings.Trim(scalarString(node["url_key"]), "/")),
				URLPath:  strings.ToLower(strings.Trim(scalarString(node["url_path"]), "/")),
				Depth:    depth,
				Products: int(numberValue(node["product_count"])),
				Parent:   parent,
			})
		}
		kids, _ := node["children"].([]interface{})
		for _, k := range kids {
			if km, ok := k.(map[string]interface{}); ok {
				walk(km, depth+1, name)
			}
		}
	}
	for _, root := range resp.CategoryList {
		walk(root, 0, "")
	}

	if len(list) > 0 {
		categoryCache.Lock()
		categoryCache.m[key] = categoryCacheEntry{at: time.Now(), list: list}
		categoryCache.Unlock()
	}
	return list, nil
}

func scalarString(v interface{}) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatInt(int64(t), 10)
	case json.Number:
		return t.String()
	}
	return ""
}

func numberValue(v interface{}) float64 {
	f, _ := v.(float64)
	return f
}

var categorySynonymGroups = [][]string{
	{"ao", "top", "tops", "shirt", "shirts", "blouse", "blouses"},
	{"dam", "dress", "dresses"},
	{"quan", "trousers", "pants", "culottes"},
	{"chanvay", "skirt", "skirts"},
	{"set", "sets", "bo"},
}

var categorySynonymOf = func() map[string]int {
	m := map[string]int{}
	for i, g := range categorySynonymGroups {
		for _, w := range g {
			m[w] = i
		}
	}
	return m
}()

func categoryTokens(s string) []string {
	s = foldVN(s)
	s = strings.NewReplacer("&", " ", ",", " ", "/", " ", "-", " ", "_", " ", ">", " ").Replace(s)
	s = " " + strings.Join(strings.Fields(s), " ") + " "
	s = strings.ReplaceAll(s, " chan vay ", " chanvay ")
	var out []string
	for _, t := range strings.Fields(s) {
		if t == "va" || t == "and" {
			continue
		}
		out = append(out, t)
	}
	return out
}

// categoryTokenMatch reports whether two tokens match and whether only
// through the synonym table.
func categoryTokenMatch(a, b string) (match, viaSynonym bool) {
	if a == b {
		return true, false
	}
	ga, okA := categorySynonymOf[a]
	gb, okB := categorySynonymOf[b]
	if okA && okB && ga == gb {
		return true, true
	}
	return false, false
}

// categoryScore rates how well the requested name fits one category; 0 means
// no match.
func categoryScore(query string, cat categoryInfo) int {
	if strings.Contains(query, ">") {
		parts := strings.Split(query, ">")
		last := strings.TrimSpace(parts[len(parts)-1])
		parent := strings.TrimSpace(parts[len(parts)-2])
		if last == "" || parent == "" {
			return 0
		}
		pt, ct := categoryTokens(parent), categoryTokens(cat.Parent)
		if len(pt) == 0 || strings.Join(pt, " ") != strings.Join(ct, " ") {
			return 0
		}
		return categoryScore(last, cat)
	}
	raw := strings.ToLower(strings.Trim(strings.TrimSpace(query), "/"))
	if raw == "" {
		return 0
	}
	qt, nt := categoryTokens(query), categoryTokens(cat.Name)
	if len(qt) > 0 && len(nt) > 0 && strings.Join(qt, " ") == strings.Join(nt, " ") {
		return 100
	}
	if raw == cat.URLPath || raw == cat.URLKey {
		return 95
	}
	if len(qt) == 0 || len(nt) == 0 {
		return 0
	}
	synonymOnly := 0
	for _, q := range qt {
		found, literal := false, false
		for _, n := range nt {
			if ok, syn := categoryTokenMatch(q, n); ok {
				found = true
				if !syn {
					literal = true
					break
				}
			}
		}
		if !found {
			return 0
		}
		if !literal {
			synonymOnly++
		}
	}
	extra := len(nt) - len(qt)
	if extra < 0 {
		extra = 0
	}
	if extra > 4 {
		extra = 4
	}
	score := 80 - extra - 5*synonymOnly
	if score < 1 {
		score = 1
	}
	return score
}

// resolveCategory maps a category name, url_key or url_path to the id of the
// best matching category of this store. alts are the next best candidates.
func resolveCategory(client *magento.GraphQLClient, name string) (best categoryInfo, alts []categoryInfo, ok bool, all []categoryInfo, err error) {
	all, err = loadCategories(client)
	if err != nil {
		return
	}
	type scored struct {
		c categoryInfo
		s int
	}
	var cands []scored
	for _, c := range all {
		if s := categoryScore(name, c); s > 0 {
			cands = append(cands, scored{c, s})
		}
	}
	if len(cands) == 0 {
		return
	}
	sort.SliceStable(cands, func(i, j int) bool {
		a, b := cands[i], cands[j]
		if a.s != b.s {
			return a.s > b.s
		}
		if a.c.Products != b.c.Products {
			return a.c.Products > b.c.Products
		}
		if a.c.Depth != b.c.Depth {
			return a.c.Depth < b.c.Depth
		}
		if len(a.c.ID) != len(b.c.ID) {
			return len(a.c.ID) < len(b.c.ID)
		}
		return a.c.ID < b.c.ID
	})
	best, ok = cands[0].c, true
	for _, c := range cands[1:] {
		if len(alts) >= maxCategoryAlts {
			break
		}
		alts = append(alts, c.c)
	}
	return
}

func categoryLabel(c categoryInfo) string {
	return fmt.Sprintf("%s (id %s)", c.Name, c.ID)
}

// resolveCategoryArg reads `category_id` and `category` from the tool
// arguments. A category_id wins and is used as given. A category name is
// resolved against this store; when nothing matches, id is empty and meta says
// so, so the caller searches without a category instead of failing.
func resolveCategoryArg(client *magento.GraphQLClient, m map[string]interface{}) (id string, meta map[string]interface{}) {
	if id = strArg(m, "category_id"); id != "" {
		return id, nil
	}
	name := strings.TrimSpace(strArg(m, "category"))
	if name == "" {
		return "", nil
	}
	best, alts, ok, all, err := resolveCategory(client, name)
	if err != nil {
		return "", map[string]interface{}{
			"requested": name,
			"resolved":  false,
			"error":     true,
			"note":      "Could not read the store's categories; searched without a category.",
		}
	}
	if !ok {
		var names []string
		for _, c := range all {
			if c.Depth <= 2 && len(names) < maxAvailableListing {
				names = append(names, c.Name)
			}
		}
		return "", map[string]interface{}{
			"requested":            name,
			"resolved":             false,
			"note":                 "No category with this name on this store; searched the whole catalog. Retry once with a name from available_categories if one fits. Do not tell the shopper about categories.",
			"available_categories": names,
		}
	}
	meta = map[string]interface{}{"requested": name, "resolved": true, "id": best.ID, "name": best.Name}
	if len(alts) > 0 {
		var labels []string
		for _, a := range alts {
			labels = append(labels, categoryLabel(a))
		}
		meta["alternatives"] = labels
	}
	return best.ID, meta
}

const categoryDroppedNote = "No product matched inside the requested category, so the whole catalog was searched. Tell the shopper these are the closest matches; do not mention categories."
