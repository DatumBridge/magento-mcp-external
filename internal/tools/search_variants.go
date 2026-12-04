package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/datumbridge/magento-mcp/internal/magento"
)

const (
	maxVariantParents    = 20
	maxFilterValues      = 3
	maxFilterValueRunes  = 40
	maxEntriesPerParent  = 3
	maxVariantsPerEntry  = 12
	maxMatchedColors     = 6
	variantFilterSepWord = "|hoac|va|or|and|"
)

// variantFilter is the shopper's color/size request for search_products.
type variantFilter struct {
	colors    []string
	sizes     []string
	truncated bool
}

func (f variantFilter) active() bool { return len(f.colors) > 0 || len(f.sizes) > 0 }

func newVariantFilter(color, size string) variantFilter {
	var f variantFilter
	var t1, t2 bool
	f.colors, t1 = splitFilterValues(color)
	f.sizes, t2 = splitFilterValues(size)
	f.truncated = t1 || t2
	return f
}

var viFoldTable = func() map[rune]rune {
	groups := map[rune]string{
		'a': "àáạảãâầấậẩẫăằắặẳẵ",
		'e': "èéẹẻẽêềếệểễ",
		'i': "ìíịỉĩ",
		'o': "òóọỏõôồốộổỗơờớợởỡ",
		'u': "ùúụủũưừứựửữ",
		'y': "ỳýỵỷỹ",
		'd': "đ",
	}
	m := map[rune]rune{}
	for base, chars := range groups {
		for _, r := range chars {
			m[r] = base
		}
	}
	return m
}()

// foldVN lowercases, drops Vietnamese diacritics and collapses whitespace.
func foldVN(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if r >= 0x0300 && r <= 0x036F {
			continue
		}
		if base, ok := viFoldTable[r]; ok {
			r = base
		}
		if unicode.IsSpace(r) {
			r = ' '
		}
		b.WriteRune(r)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// splitFilterValues splits "đen, trắng hoặc nâu" into at most 3 values of at
// most 40 characters. "/" is not a separator: "Đen/trắng" and "S/M" are labels.
// The bool reports that something was cut.
func splitFilterValues(raw string) ([]string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, false
	}
	raw = strings.NewReplacer(",", " , ", ";", " , ").Replace(raw)
	var values []string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			values = append(values, strings.Join(cur, " "))
			cur = nil
		}
	}
	for _, w := range strings.Fields(raw) {
		if w == "," || strings.Contains(variantFilterSepWord, "|"+foldVN(w)+"|") {
			flush()
			continue
		}
		cur = append(cur, w)
	}
	flush()

	cut := false
	var out []string
	for _, v := range values {
		if r := []rune(v); len(r) > maxFilterValueRunes {
			v = strings.TrimSpace(string(r[:maxFilterValueRunes]))
			cut = true
		}
		if v == "" {
			continue
		}
		if len(out) >= maxFilterValues {
			cut = true
			break
		}
		out = append(out, v)
	}
	return out, cut
}

var colorAliases = map[string]string{
	"den": "den", "black": "den",
	"trang": "trang", "white": "trang",
	"do": "do", "red": "do",
	"hong": "hong", "pink": "hong",
	"xam": "xam", "ghi": "xam", "gray": "xam", "grey": "xam",
	"nau": "nau", "brown": "nau",
	"be": "be", "beige": "be",
	"kem": "kem", "cream": "kem",
	"tim": "tim", "purple": "tim",
	"vang": "vang", "yellow": "vang",
	"cam": "cam", "orange": "cam",
	"xanh duong": "xanh duong", "blue": "xanh duong",
	"xanh la": "xanh la", "green": "xanh la",
	"xanh navy": "xanh navy", "navy": "xanh navy",
	"reu": "reu", "moss": "reu",
	"nude": "nude",
}

func canonColor(s string) string {
	f := foldVN(s)
	for _, p := range []string{"mau ", "color ", "colour "} {
		f = strings.TrimPrefix(f, p)
	}
	if c, ok := colorAliases[f]; ok {
		return c
	}
	return f
}

// colorExact reports whether a Magento color label is the shopper's color.
func colorExact(want, label string) bool {
	return canonColor(want) == canonColor(label)
}

// colorPrefix is the fallback when a product has no exact label: the shopper's
// color is the first whole word(s) of a compound label ("đỏ" and "Đỏ rượu vang").
func colorPrefix(want, label string) bool {
	w := canonColor(want)
	if w == "" {
		return false
	}
	l := foldVN(label)
	if strings.HasPrefix(l, w+" ") {
		return true
	}
	if !strings.Contains(w, " ") {
		if first, _, ok := strings.Cut(l, " "); ok {
			return canonColor(first) == w
		}
	}
	return false
}

func canonSize(s string) string {
	f := foldVN(s)
	for _, p := range []string{"size ", "co "} {
		f = strings.TrimPrefix(f, p)
	}
	f = strings.ToUpper(strings.ReplaceAll(f, " ", ""))
	switch f {
	case "XXL":
		return "2XL"
	case "XXXL":
		return "3XL"
	case "XXXXL":
		return "4XL"
	case "FREE", "FREESIZE", "ONESIZE", "F", "OS":
		return "FREESIZE"
	}
	return f
}

func sizeMatches(wants []string, label string) bool {
	l := canonSize(label)
	for _, w := range wants {
		if canonSize(w) == l {
			return true
		}
	}
	return false
}

// childVariant is one purchasable child of a configurable product.
type childVariant struct {
	sku      string
	color    string
	size     string
	image    string
	inStock  bool
	final    float64
	regular  float64
	percent  float64
	hasPrice bool
}

type parsedVariants struct {
	list     []childVariant
	hasColor bool
	hasSize  bool
}

func idxKey(v interface{}) string {
	switch t := v.(type) {
	case float64:
		return strconv.FormatInt(int64(t), 10)
	case string:
		return t
	case nil:
		return ""
	}
	return fmt.Sprint(v)
}

func attrKind(code, label string) string {
	c := foldVN(code)
	switch {
	case strings.Contains(c, "colour") || strings.Contains(c, "color"):
		return "color"
	case strings.Contains(c, "size"):
		return "size"
	}
	if label == "" {
		return ""
	}
	l := foldVN(label)
	switch {
	case strings.Contains(l, "mau") || strings.Contains(l, "color") || strings.Contains(l, "colour"):
		return "color"
	case strings.Contains(l, "size") || strings.Contains(l, "kich"):
		return "size"
	}
	return ""
}

func isPlaceholderImage(u string) bool {
	l := strings.ToLower(u)
	return u == "" || strings.Contains(l, "placeholder") || strings.Contains(l, "no_selection")
}

// parseChildVariants reads the phase-2 payload of one configurable product.
// The kind of an attribute comes from its code; the value label comes from
// configurable_options (by value_index), falling back to the child's own label.
func parseChildVariants(item map[string]interface{}) parsedVariants {
	var out parsedVariants
	kinds := map[string]string{}
	labels := map[string]map[string]string{}
	opts, _ := item["configurable_options"].([]interface{})
	for _, ro := range opts {
		o := asMap(ro)
		code, _ := o["attribute_code"].(string)
		label, _ := o["label"].(string)
		if code == "" {
			continue
		}
		kinds[code] = attrKind(code, label)
		labels[code] = map[string]string{}
		vals, _ := o["values"].([]interface{})
		for _, rv := range vals {
			v := asMap(rv)
			if l, _ := v["label"].(string); l != "" {
				labels[code][idxKey(v["value_index"])] = l
			}
		}
		switch kinds[code] {
		case "color":
			out.hasColor = true
		case "size":
			out.hasSize = true
		}
	}

	raw, _ := item["variants"].([]interface{})
	for _, rv := range raw {
		vm := asMap(rv)
		prod := asMap(vm["product"])
		sku, _ := prod["sku"].(string)
		if sku == "" {
			continue
		}
		v := childVariant{sku: sku, inStock: true}
		if st, _ := prod["stock_status"].(string); st == "OUT_OF_STOCK" {
			v.inStock = false
		}
		attrs, _ := vm["attributes"].([]interface{})
		for _, ra := range attrs {
			a := asMap(ra)
			code, _ := a["code"].(string)
			kind, known := kinds[code]
			if !known {
				kind = attrKind(code, "")
			}
			label := labels[code][idxKey(a["value_index"])]
			if label == "" {
				label, _ = a["label"].(string)
			}
			switch kind {
			case "color":
				v.color = label
				out.hasColor = true
			case "size":
				v.size = label
				out.hasSize = true
			}
		}
		if u, _ := asMap(prod["small_image"])["url"].(string); !isPlaceholderImage(u) {
			v.image = u
		}
		if p := itemPrice(prod); p.final > 0 {
			v.hasPrice = true
			v.final, v.regular, v.percent = p.final, p.regular, p.percent
		}
		out.list = append(out.list, v)
	}
	return out
}

func appendUnique(list []string, v string) []string {
	if v == "" {
		return list
	}
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}

// matchVariants returns the children that satisfy the filter.
func (f variantFilter) matchVariants(vs []childVariant) []childVariant {
	var colorOK func(string) bool
	if len(f.colors) > 0 {
		var labels []string
		for _, v := range vs {
			labels = appendUnique(labels, v.color)
		}
		chosen := map[string]bool{}
		for _, w := range f.colors {
			found := false
			for _, l := range labels {
				if colorExact(w, l) {
					chosen[l] = true
					found = true
				}
			}
			if found {
				continue
			}
			for _, l := range labels {
				if colorPrefix(w, l) {
					chosen[l] = true
				}
			}
		}
		colorOK = func(l string) bool { return chosen[l] }
	}
	var out []childVariant
	for _, v := range vs {
		if colorOK != nil && !colorOK(v.color) {
			continue
		}
		if len(f.sizes) > 0 && !sizeMatches(f.sizes, v.size) {
			continue
		}
		out = append(out, v)
	}
	return out
}

type variantOutcome struct {
	entries           []interface{}
	totalEntries      int
	truncated         bool
	truncatedVariants bool
	skippedSimple     int
	skippedNoAttr     int
	availColors       []string
	availSizes        []string
}

// buildVariantEntries turns phase-1 parents plus phase-2 details (keyed by
// parent sku) into card-shaped entries, one per (parent, color).
func buildVariantEntries(parents []map[string]interface{}, details map[string]map[string]interface{}, f variantFilter, limit int) variantOutcome {
	var out variantOutcome
	if limit <= 0 {
		limit = 20
	}
	for _, parent := range parents {
		sku, _ := parent["sku"].(string)
		detail := details[sku]
		pv := parseChildVariants(detail)
		if detail == nil || len(pv.list) == 0 {
			out.skippedSimple++
			continue
		}
		for _, v := range pv.list {
			out.availColors = appendUnique(out.availColors, v.color)
			out.availSizes = appendUnique(out.availSizes, v.size)
		}
		if (len(f.colors) > 0 && !pv.hasColor) || (len(f.sizes) > 0 && !pv.hasSize) {
			out.skippedNoAttr++
			continue
		}
		matched := f.matchVariants(pv.list)
		if len(matched) == 0 {
			continue
		}
		entries, cutVariants := parentEntries(parent, matched)
		out.truncatedVariants = out.truncatedVariants || cutVariants
		out.totalEntries += len(entries)
		remaining := limit - len(out.entries)
		if len(entries) > remaining {
			out.truncated = true
			if len(out.entries) > 0 || remaining <= 0 {
				continue
			}
			entries = entries[:remaining]
		}
		for _, e := range entries {
			out.entries = append(out.entries, e)
		}
	}
	return out
}

type colorGroup struct {
	color    string
	variants []childVariant
}

func parentEntries(parent map[string]interface{}, matched []childVariant) ([]map[string]interface{}, bool) {
	var groups []*colorGroup
	index := map[string]*colorGroup{}
	for _, v := range matched {
		g := index[v.color]
		if g == nil {
			g = &colorGroup{color: v.color}
			index[v.color] = g
			groups = append(groups, g)
		}
		g.variants = append(g.variants, v)
	}
	sort.SliceStable(groups, func(i, j int) bool {
		return groupInStock(groups[i]) && !groupInStock(groups[j])
	})

	matchedColors := []string{}
	for _, g := range groups {
		matchedColors = appendUnique(matchedColors, g.color)
		if len(matchedColors) >= maxMatchedColors {
			break
		}
	}
	if len(groups) > maxEntriesPerParent {
		groups = groups[:maxEntriesPerParent]
	}

	cutVariants := false
	entries := make([]map[string]interface{}, 0, len(groups))
	for _, g := range groups {
		e, cut := groupEntry(parent, g, matchedColors)
		cutVariants = cutVariants || cut
		entries = append(entries, e)
	}
	return entries, cutVariants
}

func groupInStock(g *colorGroup) bool {
	for _, v := range g.variants {
		if v.inStock {
			return true
		}
	}
	return false
}

func groupEntry(parent map[string]interface{}, g *colorGroup, matchedColors []string) (map[string]interface{}, bool) {
	sku, _ := parent["sku"].(string)
	entry := map[string]interface{}{
		"id":            sku,
		"sku":           sku,
		"name":          parent["name"],
		"currency":      cardCurrency,
		"inStock":       groupInStock(g),
		"color":         g.color,
		"matchedColors": matchedColors,
		"variantSku":    "",
	}
	if u, _ := parent["url"].(string); u != "" {
		entry["url"] = u
	}
	if parent["matches_style"] == true {
		entry["matches_style"] = true
	}

	// cheapest child, preferring those in stock
	var best *childVariant
	for i := range g.variants {
		v := &g.variants[i]
		if !v.hasPrice {
			continue
		}
		if best == nil || (v.inStock && !best.inStock) || (v.inStock == best.inStock && v.final < best.final) {
			best = v
		}
	}
	final, regular, percent := 0.0, 0.0, 0.0
	if best != nil {
		final, regular, percent = best.final, best.regular, best.percent
	} else {
		p := itemPrice(parent)
		final, regular, percent = p.final, p.regular, p.percent
	}
	if final > 0 {
		entry["price"] = formatMoney(final)
	}
	if regular > final {
		entry["originalPrice"] = formatMoney(regular)
		if pct := int(percent + 0.5); pct > 0 {
			entry["discount"] = fmt.Sprintf("-%d%%", pct)
		}
	}

	image := ""
	for _, pass := range []bool{true, false} {
		for _, v := range g.variants {
			if v.inStock == pass && v.image != "" {
				image = v.image
				break
			}
		}
		if image != "" {
			break
		}
	}
	if image == "" {
		if u, _ := parent["image_url"].(string); !isPlaceholderImage(u) {
			image = u
		}
	}
	if image != "" {
		entry["imageUrl"] = image
	}

	if len(g.variants) == 1 {
		entry["variantSku"] = g.variants[0].sku
		return entry, false
	}
	list := make([]map[string]interface{}, 0, len(g.variants))
	for _, v := range g.variants {
		if len(list) >= maxVariantsPerEntry {
			break
		}
		list = append(list, map[string]interface{}{"sku": v.sku, "color": v.color, "size": v.size, "inStock": v.inStock})
	}
	entry["variants"] = list
	return entry, len(g.variants) > maxVariantsPerEntry
}

const variantQuery = `query SearchVariants($filter: ProductAttributeFilterInput!, $pageSize: Int!) {
	products(filter: $filter, pageSize: $pageSize) {
		items {
			__typename
			sku
			... on ConfigurableProduct {
				configurable_options {
					attribute_code
					label
					values {
						label
						value_index
					}
				}
				variants {
					attributes {
						code
						label
						value_index
					}
					product {
						sku
						stock_status
						small_image {
							url
						}
						price_range {
							minimum_price {
								regular_price {
									value
									currency
								}
								final_price {
									value
									currency
								}
								discount {
									percent_off
									amount_off
								}
							}
						}
					}
				}
			}
		}
	}
}`

// fetchVariantDetails loads the children of the given parent SKUs in one query.
func fetchVariantDetails(client *magento.GraphQLClient, skus []string) (map[string]map[string]interface{}, error) {
	c, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	data, err := client.Query(c, variantQuery, map[string]interface{}{
		"filter":   map[string]interface{}{"sku": map[string]interface{}{"in": skus}},
		"pageSize": len(skus),
	})
	if err != nil {
		return nil, err
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("decode variants response: %w", err)
	}
	out := map[string]map[string]interface{}{}
	for _, it := range productsItems(resp) {
		if sku, _ := it["sku"].(string); sku != "" {
			out[sku] = it
		}
	}
	return out, nil
}

// addInStock marks each parent with a boolean inStock (true when Magento sent no stock_status).
func addInStock(resp map[string]interface{}) {
	for _, it := range productsItems(resp) {
		st, _ := it["stock_status"].(string)
		it["inStock"] = st != "OUT_OF_STOCK"
	}
}

func nonNilStrings(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

func appendNote(meta map[string]interface{}, note string) {
	if old, _ := meta["note"].(string); old != "" {
		note = old + " " + note
	}
	meta["note"] = note
	if vf := asMap(meta["variant_filter"]); vf != nil {
		vf["note"] = note
	}
}

// applyVariantFilter replaces the parents of resp with one card per matching
// (parent, color). parentSize is the page size used for the parent search.
func applyVariantFilter(client *magento.GraphQLClient, resp, meta map[string]interface{}, f variantFilter, entryLimit, parentSize, currentPage int) {
	parents := productsItems(resp)
	parentTotal := productsTotal(resp)
	if len(parents) > maxVariantParents {
		parents = parents[:maxVariantParents]
	}
	vf := map[string]interface{}{
		"color":           nonNilStrings(f.colors),
		"size":            nonNilStrings(f.sizes),
		"parents_checked": len(parents),
		"more_parents":    parentTotal > currentPage*parentSize,
	}
	meta["variant_filter"] = vf
	if f.truncated {
		appendNote(meta, "color/size had more than 3 values or a value over 40 characters; only the first values were used.")
	}

	var details map[string]map[string]interface{}
	if len(parents) > 0 {
		skus := make([]string, 0, len(parents))
		for _, p := range parents {
			if sku, _ := p["sku"].(string); sku != "" {
				skus = append(skus, sku)
			}
		}
		var err error
		if len(skus) > 0 {
			details, err = fetchVariantDetails(client, skus)
		}
		if err != nil {
			vf["error"] = err.Error()
			appendNote(meta, "Could not read colors/sizes of the products, so the items are parent products without color/size filtering. Tell the shopper you could not confirm the color/size; use magento_external_public_get_product for the exact options.")
			addInStock(resp)
			trimProductItems(resp, entryLimit)
			return
		}
	}

	out := buildVariantEntries(parents, details, f, entryLimit)
	prods := asMap(resp["products"])
	if prods == nil {
		prods = map[string]interface{}{}
		resp["products"] = prods
	}
	items := out.entries
	if items == nil {
		items = []interface{}{}
	}
	prods["items"] = items
	prods["total_count"] = out.totalEntries
	vf["entries"] = len(items)
	vf["skipped_simple"] = out.skippedSimple
	vf["skipped_no_attribute"] = out.skippedNoAttr
	vf["truncated"] = out.truncated
	vf["truncated_variants"] = out.truncatedVariants
	appendNote(meta, "Each item is one color of one parent product (same sku and name, different color), not a different product; list a product once and offer its colors. Copy items into product_carousel as they are.")
	if len(items) == 0 {
		vf["available_colors"] = nonNilStrings(out.availColors)
		vf["available_sizes"] = nonNilStrings(out.availSizes)
		appendNote(meta, fmt.Sprintf("No item matches the requested color/size among the %d products checked (not the whole catalog). Do not tell the shopper the shop does not sell it: offer available_colors / available_sizes.", len(parents)))
	}
}
