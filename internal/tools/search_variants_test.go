package tools

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFoldVN(t *testing.T) {
	cases := map[string]string{
		"Đen":          "den",
		"  Hồng  đất ": "hong dat",
		"Đỏ rượu vang": "do ruou vang",
		"XANH LÁ":      "xanh la",
		"màu đen":      "mau den",
		"Trắng":        "trang",
	}
	for in, want := range cases {
		if got := foldVN(in); got != want {
			t.Errorf("foldVN(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSplitFilterValues(t *testing.T) {
	cases := []struct {
		in        string
		want      []string
		truncated bool
	}{
		{"", nil, false},
		{"   ", nil, false},
		{"đen", []string{"đen"}, false},
		{"đen, trắng", []string{"đen", "trắng"}, false},
		{"đen hoặc trắng", []string{"đen", "trắng"}, false},
		{"black or white", []string{"black", "white"}, false},
		{"orange", []string{"orange"}, false},
		{"Sand", []string{"Sand"}, false},
		{"S/M", []string{"S/M"}, false},
		{"Đen/trắng", []string{"Đen/trắng"}, false},
		{"hồng đất", []string{"hồng đất"}, false},
		{"a, b, c, d", []string{"a", "b", "c", "d"}, false},
		{"đen, trắng hoặc nâu, be và kem, xanh", []string{"đen", "trắng", "nâu", "be", "kem", "xanh"}, false},
		{"S, M, L, XL, XXL", []string{"S", "M", "L", "XL", "XXL"}, false},
		{strings.Repeat("x", 45), []string{strings.Repeat("x", 40)}, true},
	}
	for _, tc := range cases {
		got, cut := splitFilterValues(tc.in)
		if len(got) != len(tc.want) || cut != tc.truncated {
			t.Errorf("splitFilterValues(%q) = %v,%v want %v,%v", tc.in, got, cut, tc.want, tc.truncated)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("splitFilterValues(%q)[%d] = %q want %q", tc.in, i, got[i], tc.want[i])
			}
		}
	}
	long := make([]rune, 60)
	for i := range long {
		long[i] = 'a'
	}
	got, cut := splitFilterValues(string(long))
	if len(got) != 1 || len([]rune(got[0])) != 40 || !cut {
		t.Errorf("long value not cut to 40: %v %v", got, cut)
	}
}

func TestColorMatching(t *testing.T) {
	exact := []struct {
		want, label string
		ok          bool
	}{
		{"đen", "Đen", true},
		{"Đen", "Đen", true},
		{"BLACK", "Đen", true},
		{"màu đen", "Đen", true},
		{"đen", "Trắng đen", false},
		{"đen", "Xanh đen", false},
		{"đen", "Đen viền trắng", false},
		{"xanh navy", "Xanh navy", true},
		{"navy", "Xanh navy", true},
		{"Hồng đất", "hồng đất", true},
	}
	for _, tc := range exact {
		if got := colorExact(tc.want, tc.label); got != tc.ok {
			t.Errorf("colorExact(%q,%q) = %v want %v", tc.want, tc.label, got, tc.ok)
		}
	}
	prefix := []struct {
		want, label string
		ok          bool
	}{
		{"đỏ", "Đỏ rượu vang", true},
		{"hồng", "Hồng đất", true},
		{"xanh", "Xanh lá", true},
		{"đen", "Trắng đen", false},
		{"đen", "Xanh đen", false},
		{"be", "Bebe", false},
		{"đỏ", "Đỏ", false},
	}
	for _, tc := range prefix {
		if got := colorPrefix(tc.want, tc.label); got != tc.ok {
			t.Errorf("colorPrefix(%q,%q) = %v want %v", tc.want, tc.label, got, tc.ok)
		}
	}
}

func TestSizeMatching(t *testing.T) {
	cases := []struct {
		want, label string
		ok          bool
	}{
		{"s", "S", true},
		{"size S", "S", true},
		{"S", "XS", false},
		{"L", "XL", false},
		{"XXL", "2XL", true},
		{"2XL", "XXL", true},
		{"free size", "Free size", true},
		{"free", "FREESIZE", true},
		{"38", "38", true},
		{"38", "380", false},
		{"S/M", "S/M", true},
		{"S", "S/M", false},
	}
	for _, tc := range cases {
		if got := sizeMatches([]string{tc.want}, tc.label); got != tc.ok {
			t.Errorf("sizeMatches(%q,%q) = %v want %v", tc.want, tc.label, got, tc.ok)
		}
	}
}

const dressDetail = `{
  "sku": "DR-1", "__typename": "ConfigurableProduct",
  "configurable_options": [
    {"attribute_code": "color", "label": "Màu sắc", "values": [{"label": "Đen", "value_index": 10}, {"label": "Trắng", "value_index": 11}, {"label": "Trắng đen", "value_index": 12}]},
    {"attribute_code": "size", "label": "Kích cỡ", "values": [{"label": "S", "value_index": 1}, {"label": "M", "value_index": 2}, {"label": "XS", "value_index": 3}]}
  ],
  "variants": [
    {"attributes": [{"code": "color", "label": "Đen", "value_index": 10}, {"code": "size", "label": "S", "value_index": 1}],
     "product": {"sku": "DR-1-BLK-S", "stock_status": "IN_STOCK", "small_image": {"url": "https://img/blk.jpg"},
       "price_range": {"minimum_price": {"regular_price": {"value": 1000000}, "final_price": {"value": 800000}, "discount": {"percent_off": 20}}}}},
    {"attributes": [{"code": "color", "label": "Đen", "value_index": 10}, {"code": "size", "label": "M", "value_index": 2}],
     "product": {"sku": "DR-1-BLK-M", "stock_status": "OUT_OF_STOCK", "small_image": {"url": "https://img/placeholder/x.jpg"},
       "price_range": {"minimum_price": {"regular_price": {"value": 900000}, "final_price": {"value": 900000}}}}},
    {"attributes": [{"code": "color", "label": "Trắng", "value_index": 11}, {"code": "size", "label": "S", "value_index": 1}],
     "product": {"sku": "DR-1-WHT-S", "stock_status": "IN_STOCK",
       "price_range": {"minimum_price": {"regular_price": {"value": 900000}, "final_price": {"value": 900000}}}}},
    {"attributes": [{"code": "color", "label": "Trắng đen", "value_index": 12}, {"code": "size", "label": "XS", "value_index": 3}],
     "product": {"sku": "DR-1-MIX-XS", "stock_status": "IN_STOCK",
       "price_range": {"minimum_price": {"regular_price": {"value": 900000}, "final_price": {"value": 900000}}}}}
  ]
}`

func decodeMap(t *testing.T, raw string) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func dressParents() []map[string]interface{} {
	return []map[string]interface{}{{
		"sku": "DR-1", "name": "Đầm A", "url": "https://shop/dam-a.html", "image_url": "https://img/parent.jpg",
	}}
}

func entriesOf(o variantOutcome) []map[string]interface{} {
	var out []map[string]interface{}
	for _, e := range o.entries {
		out = append(out, e.(map[string]interface{}))
	}
	return out
}

func TestBuildVariantEntriesColorOnly(t *testing.T) {
	details := map[string]map[string]interface{}{"DR-1": decodeMap(t, dressDetail)}
	o := buildVariantEntries(dressParents(), details, newVariantFilter("đen", ""), 20)
	es := entriesOf(o)
	if len(es) != 1 {
		t.Fatalf("entries = %d, want 1 (only Đen, not Trắng đen): %v", len(es), es)
	}
	e := es[0]
	if e["color"] != "Đen" || e["sku"] != "DR-1" || e["name"] != "Đầm A" {
		t.Errorf("bad entry %v", e)
	}
	vs := e["variants"].([]map[string]interface{})
	if len(vs) != 2 {
		t.Fatalf("variants = %d, want 2 sizes of Đen", len(vs))
	}
	if e["inStock"] != true {
		t.Errorf("inStock should be true: one child is in stock")
	}
	if e["variantSku"] != "" {
		t.Errorf("variantSku must be empty with several children")
	}
	if e["price"] != "800,000" || e["originalPrice"] != "1,000,000" || e["discount"] != "-20%" {
		t.Errorf("price from cheapest in-stock child expected: %v", e)
	}
	if e["imageUrl"] != "https://img/blk.jpg" {
		t.Errorf("imageUrl = %v", e["imageUrl"])
	}
}

func TestBuildVariantEntriesSizeOnly(t *testing.T) {
	details := map[string]map[string]interface{}{"DR-1": decodeMap(t, dressDetail)}
	o := buildVariantEntries(dressParents(), details, newVariantFilter("", "S"), 20)
	es := entriesOf(o)
	if len(es) != 2 {
		t.Fatalf("entries = %d, want 2 colors with size S (not XS): %v", len(es), es)
	}
	for _, e := range es {
		if e["variantSku"] == "" {
			t.Errorf("one child per color: variantSku expected: %v", e)
		}
		if mc := e["matchedColors"].([]string); len(mc) != 2 {
			t.Errorf("matchedColors = %v", mc)
		}
	}
	if es[0]["color"] != "Đen" || es[1]["color"] != "Trắng" {
		t.Errorf("order unexpected: %v %v", es[0]["color"], es[1]["color"])
	}
}

func TestBuildVariantEntriesBoth(t *testing.T) {
	details := map[string]map[string]interface{}{"DR-1": decodeMap(t, dressDetail)}
	o := buildVariantEntries(dressParents(), details, newVariantFilter("đen", "M"), 20)
	es := entriesOf(o)
	if len(es) != 1 {
		t.Fatalf("entries = %d", len(es))
	}
	e := es[0]
	if e["variantSku"] != "DR-1-BLK-M" || e["inStock"] != false {
		t.Errorf("out-of-stock child must stay with inStock=false: %v", e)
	}
	if e["imageUrl"] != "https://img/parent.jpg" {
		t.Errorf("placeholder child image must fall back to parent: %v", e["imageUrl"])
	}
	if _, has := e["variants"]; has {
		t.Errorf("variants omitted when variantSku is set")
	}
}

func TestBuildVariantEntriesInStockFirstAndPrefix(t *testing.T) {
	raw := `{"sku":"DR-2","configurable_options":[{"attribute_code":"color","label":"Màu","values":[{"label":"Đỏ rượu vang","value_index":1},{"label":"Hồng","value_index":2}]}],
	"variants":[
	 {"attributes":[{"code":"color","label":"Đỏ rượu vang","value_index":1}],"product":{"sku":"A","stock_status":"OUT_OF_STOCK"}},
	 {"attributes":[{"code":"color","label":"Hồng","value_index":2}],"product":{"sku":"B","stock_status":"IN_STOCK"}}]}`
	parents := []map[string]interface{}{{"sku": "DR-2", "name": "Đầm B"}}
	details := map[string]map[string]interface{}{"DR-2": decodeMap(t, raw)}

	es := entriesOf(buildVariantEntries(parents, details, newVariantFilter("đỏ, hồng", ""), 20))
	if len(es) != 2 || es[0]["color"] != "Hồng" {
		t.Fatalf("in-stock color must come first: %v", es)
	}

	es = entriesOf(buildVariantEntries(parents, details, newVariantFilter("đỏ", ""), 20))
	if len(es) != 1 || es[0]["color"] != "Đỏ rượu vang" || es[0]["inStock"] != false {
		t.Fatalf("prefix fallback expected: %v", es)
	}
}

func TestBuildVariantEntriesSkips(t *testing.T) {
	sizeOnly := `{"sku":"SZ","configurable_options":[{"attribute_code":"size","label":"Size","values":[{"label":"S","value_index":1}]}],
	"variants":[{"attributes":[{"code":"size","label":"S","value_index":1}],"product":{"sku":"SZ-S","stock_status":"IN_STOCK"}}]}`
	parents := []map[string]interface{}{
		{"sku": "SZ", "name": "Chỉ size"},
		{"sku": "SIMPLE", "name": "Simple"},
		{"sku": "DR-1", "name": "Đầm A"},
	}
	details := map[string]map[string]interface{}{
		"SZ":     decodeMap(t, sizeOnly),
		"SIMPLE": decodeMap(t, `{"sku":"SIMPLE"}`),
		"DR-1":   decodeMap(t, dressDetail),
	}

	o := buildVariantEntries(parents, details, newVariantFilter("đen", ""), 20)
	if o.skippedSimple != 1 || o.skippedNoAttr != 1 || len(o.entries) != 1 {
		t.Errorf("skipped_simple=%d skipped_no_attr=%d entries=%d", o.skippedSimple, o.skippedNoAttr, len(o.entries))
	}

	o = buildVariantEntries(parents, details, newVariantFilter("", "S"), 20)
	es := entriesOf(o)
	if len(es) != 3 {
		t.Fatalf("size-only parent must still match a size filter: %d entries", len(es))
	}
	if es[0]["sku"] != "SZ" || es[0]["color"] != "" || es[0]["variantSku"] != "SZ-S" {
		t.Errorf("size-only entry unexpected: %v", es[0])
	}
}

func TestBuildVariantEntriesNoMatchAndLimits(t *testing.T) {
	details := map[string]map[string]interface{}{"DR-1": decodeMap(t, dressDetail)}
	o := buildVariantEntries(dressParents(), details, newVariantFilter("tím", ""), 20)
	if len(o.entries) != 0 || len(o.availColors) != 3 || len(o.availSizes) != 3 {
		t.Errorf("no match must keep available_*: %+v", o)
	}

	// limit by whole parents: second parent's entries do not fit
	parents := []map[string]interface{}{{"sku": "DR-1", "name": "A"}, {"sku": "DR-3", "name": "C"}}
	d3 := decodeMap(t, dressDetail)
	d3["sku"] = "DR-3"
	details["DR-3"] = d3
	o = buildVariantEntries(parents, details, newVariantFilter("", "S"), 3)
	if len(o.entries) != 2 || !o.truncated || o.totalEntries != 4 {
		t.Errorf("entries=%d truncated=%v total=%d", len(o.entries), o.truncated, o.totalEntries)
	}
}

func TestVariantsCappedAt12(t *testing.T) {
	var variants string
	for i := 0; i < 15; i++ {
		if i > 0 {
			variants += ","
		}
		variants += `{"attributes":[{"code":"color","label":"Đen","value_index":1},{"code":"size","label":"` + string(rune('A'+i)) + `","value_index":` + string(rune('0'+i%10)) + `}],"product":{"sku":"V` + string(rune('A'+i)) + `","stock_status":"IN_STOCK"}}`
	}
	raw := `{"sku":"BIG","configurable_options":[{"attribute_code":"color","label":"Màu","values":[{"label":"Đen","value_index":1}]}],"variants":[` + variants + `]}`
	details := map[string]map[string]interface{}{"BIG": decodeMap(t, raw)}
	o := buildVariantEntries([]map[string]interface{}{{"sku": "BIG", "name": "Big"}}, details, newVariantFilter("đen", ""), 20)
	es := entriesOf(o)
	if len(es) != 1 || len(es[0]["variants"].([]map[string]interface{})) != 12 || !o.truncatedVariants {
		t.Errorf("variants must be capped at 12: %+v", o)
	}
}

func TestVariantFilterInactive(t *testing.T) {
	if newVariantFilter("", "  ").active() {
		t.Error("blank color/size must not filter")
	}
	if !newVariantFilter("đen", "").active() || !newVariantFilter("", "S").active() {
		t.Error("color or size must filter")
	}
}

func TestApplyVariantFilterWithoutParents(t *testing.T) {
	resp := map[string]interface{}{"products": map[string]interface{}{"total_count": float64(0), "items": []interface{}{}}}
	meta := map[string]interface{}{}
	applyVariantFilter(nil, resp, meta, newVariantFilter("đen", ""), 20, 20, 1)
	items := resp["products"].(map[string]interface{})["items"].([]interface{})
	vf := meta["variant_filter"].(map[string]interface{})
	if len(items) != 0 || vf["parents_checked"] != 0 || vf["more_parents"] != false {
		t.Errorf("empty search must stay empty: %v %v", items, vf)
	}
}

func TestApplyVariantFilterParentsWithoutSKUDoNotQuery(t *testing.T) {
	resp := map[string]interface{}{"products": map[string]interface{}{
		"total_count": float64(1), "items": []interface{}{map[string]interface{}{"name": "no sku"}},
	}}
	meta := map[string]interface{}{}
	applyVariantFilter(nil, resp, meta, newVariantFilter("", "S"), 20, 20, 1)
	vf := meta["variant_filter"].(map[string]interface{})
	if vf["skipped_simple"] != 1 {
		t.Errorf("parent without sku must be skipped: %v", vf)
	}
}

func TestMoreParentsFlag(t *testing.T) {
	resp := map[string]interface{}{"products": map[string]interface{}{"total_count": float64(45), "items": []interface{}{}}}
	meta := map[string]interface{}{}
	applyVariantFilter(nil, resp, meta, newVariantFilter("đen", ""), 20, 20, 2)
	if meta["variant_filter"].(map[string]interface{})["more_parents"] != true {
		t.Errorf("45 parents, page 2 of 20: more_parents must be true")
	}
}
