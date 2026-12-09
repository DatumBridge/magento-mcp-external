package tools

import (
	"net/http"
	"strings"
	"testing"
)

const devCategoryTree = `{"data":{"categoryList":[{"id":2,"name":"Default Category","url_key":"default","url_path":"default","product_count":0,"children":[
 {"id":3,"name":"Nữ","url_key":"nu","url_path":"nu","product_count":0,"children":[
  {"id":4,"name":"Áo nữ","url_key":"ao-nu","url_path":"nu/ao-nu","product_count":432,"children":[]},
  {"id":5,"name":"Váy & Đầm","url_key":"vay-dam","url_path":"nu/vay-dam","product_count":363,"children":[]},
  {"id":6,"name":"Quần nữ","url_key":"quan-nu","url_path":"nu/quan-nu","product_count":188,"children":[]},
  {"id":18,"name":"Set đồng bộ","url_key":"set-dong-bo","url_path":"nu/set-dong-bo","product_count":92,"children":[]}]},
 {"id":7,"name":"Nam","url_key":"nam","url_path":"nam","product_count":0,"children":[
  {"id":8,"name":"Áo nam","url_key":"ao-nam","url_path":"nam/ao-nam","product_count":7,"children":[]}]},
 {"id":19,"name":"Luxury Designer Collection","url_key":"luxury","url_path":"luxury","product_count":0,"children":[
  {"id":20,"name":"Dresses","url_key":"dresses","url_path":"luxury/dresses","product_count":0,"children":[
   {"id":21,"name":"Corset Mini Dresses","url_key":"corset-mini","url_path":"luxury/dresses/corset-mini","product_count":63,"children":[]}]}]}
]}]}}`

const otherSiteTree = `{"data":{"categoryList":[{"id":2,"name":"Root","url_key":"root","url_path":"root","product_count":0,"children":[
 {"id":61,"name":"Women","url_key":"women","url_path":"women","product_count":0,"children":[
  {"id":54,"name":"Tops","url_key":"tops","url_path":"women/tops","product_count":120,"children":[]},
  {"id":60,"name":"Skirts","url_key":"skirts","url_path":"women/skirts","product_count":40,"children":[]}]}]}]}}`

const emptyProductsPayload = `{"data":{"products":{"total_count":0,"page_info":{"current_page":1,"total_pages":0},"items":[]}}}`

func isCategoryQuery(c gqlCall) bool { return strings.Contains(c.Query, "categoryList") }

func filterCategory(c gqlCall) (string, bool) {
	f, _ := c.Variables["filter"].(map[string]interface{})
	cat, ok := f["category_id"].(map[string]interface{})
	if !ok {
		return "", false
	}
	v, _ := cat["eq"].(string)
	return v, true
}

func categoryAwareStub(t *testing.T, tree string, products func(c gqlCall) string) *gqlStub {
	t.Helper()
	resetCategoryCache()
	t.Cleanup(resetCategoryCache)
	return newGQLStub(t, func(c gqlCall) (int, string) {
		if isCategoryQuery(c) {
			return http.StatusOK, tree
		}
		return http.StatusOK, products(c)
	})
}

func searchCalls(s *gqlStub) []gqlCall {
	var out []gqlCall
	for _, c := range s.all() {
		if !isCategoryQuery(c) {
			out = append(out, c)
		}
	}
	return out
}

func categoryCalls(s *gqlStub) int {
	n := 0
	for _, c := range s.all() {
		if isCategoryQuery(c) {
			n++
		}
	}
	return n
}

func TestResolveCategoryMatching(t *testing.T) {
	cases := []struct {
		name  string
		query string
		want  string
	}{
		{"accented_name", "Áo nữ", "4"},
		{"unaccented_name", "ao nu", "4"},
		{"ampersand_name", "vay & dam", "5"},
		{"url_path", "nu/quan-nu", "6"},
		{"url_path_with_slashes", "/nu/quan-nu/", "6"},
		{"path_with_parent", "Nữ > Áo nữ", "4"},
		{"path_with_wrong_parent", "Nam > Áo nữ", ""},
		{"word_ao_prefers_most_products", "áo", "4"},
		{"word_dam_prefers_literal_over_synonym", "đầm", "5"},
		{"word_quan", "quần", "6"},
		{"set_synonym_bo", "bộ", "18"},
		{"luxury_brand_name", "Luxury Designer Collection", "19"},
		{"unknown", "đồ bơi", ""},
		{"empty", "  ", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stub := categoryAwareStub(t, devCategoryTree, func(gqlCall) string { return emptyProductsPayload })
			client, _, err := graphqlClientFrom(gqlArgs(t, stub.srv.URL, nil))
			if err != nil {
				t.Fatal(err)
			}
			best, _, ok, _, err := resolveCategory(client, tc.query)
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == "" {
				if ok {
					t.Fatalf("%q resolved to %s, want no match", tc.query, categoryLabel(best))
				}
				return
			}
			if !ok || best.ID != tc.want {
				t.Fatalf("%q resolved to %v (ok=%v), want id %s", tc.query, best, ok, tc.want)
			}
		})
	}
}

func TestResolveCategoryIsCachedPerStore(t *testing.T) {
	resetCategoryCache()
	t.Cleanup(resetCategoryCache)
	devStub := newGQLStub(t, func(c gqlCall) (int, string) { return http.StatusOK, devCategoryTree })
	otherStub := newGQLStub(t, func(c gqlCall) (int, string) { return http.StatusOK, otherSiteTree })

	resolve := func(url, name string) string {
		client, _, err := graphqlClientFrom(gqlArgs(t, url, nil))
		if err != nil {
			t.Fatal(err)
		}
		best, _, ok, _, err := resolveCategory(client, name)
		if err != nil || !ok {
			t.Fatalf("resolve %q on %s: ok=%v err=%v", name, url, ok, err)
		}
		return best.ID
	}
	if got := resolve(devStub.srv.URL, "áo"); got != "4" {
		t.Fatalf("dev site: áo -> %s, want 4", got)
	}
	if got := resolve(devStub.srv.URL, "quần"); got != "6" {
		t.Fatalf("dev site: quần -> %s, want 6", got)
	}
	if n := len(devStub.all()); n != 1 {
		t.Fatalf("dev site was asked for its categories %d times, want 1 (cached)", n)
	}
	if got := resolve(otherStub.srv.URL, "áo"); got != "54" {
		t.Fatalf("other site: áo -> %s, want 54 (ids differ per site)", got)
	}
}

func TestSearchProductsResolvesCategoryName(t *testing.T) {
	stub := categoryAwareStub(t, devCategoryTree, func(gqlCall) string { return oneProductPayload })
	res := handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{
		"search": "sơ mi", "category": "áo nữ",
	}))
	out := gqlDecode(t, res)
	calls := searchCalls(stub)
	if len(calls) != 1 {
		t.Fatalf("want 1 product search, got %d", len(calls))
	}
	if id, ok := filterCategory(calls[0]); !ok || id != "4" {
		t.Fatalf("category_id sent = %q (present=%v), want 4", id, ok)
	}
	meta, _ := out["search_meta"].(map[string]interface{})
	cat, _ := meta["category"].(map[string]interface{})
	if cat["id"] != "4" || cat["resolved"] != true {
		t.Fatalf("search_meta.category = %v", cat)
	}
}

func TestSearchProductsCategoryIDOverridesName(t *testing.T) {
	stub := categoryAwareStub(t, devCategoryTree, func(gqlCall) string { return oneProductPayload })
	res := handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{
		"search": "sơ mi", "category": "áo nữ", "category_id": "99",
	}))
	gqlDecode(t, res)
	if n := categoryCalls(stub); n != 0 {
		t.Fatalf("category_id given: categoryList must not be queried, got %d calls", n)
	}
	if id, _ := filterCategory(searchCalls(stub)[0]); id != "99" {
		t.Fatalf("category_id sent = %q, want 99", id)
	}
}

func TestSearchProductsUnknownCategorySearchesWholeCatalog(t *testing.T) {
	stub := categoryAwareStub(t, devCategoryTree, func(gqlCall) string { return oneProductPayload })
	res := handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{
		"search": "blazer", "category": "đồ bơi",
	}))
	out := gqlDecode(t, res)
	if _, ok := filterCategory(searchCalls(stub)[0]); ok {
		t.Fatal("unknown category must not add a category filter")
	}
	meta, _ := out["search_meta"].(map[string]interface{})
	cat, _ := meta["category"].(map[string]interface{})
	if cat["resolved"] != false {
		t.Fatalf("search_meta.category = %v, want resolved=false", cat)
	}
	if names, _ := cat["available_categories"].([]interface{}); len(names) == 0 {
		t.Fatalf("available_categories missing: %v", cat)
	}
}

func TestSearchProductsUnknownCategoryWithoutSearchIsAnError(t *testing.T) {
	stub := categoryAwareStub(t, devCategoryTree, func(gqlCall) string { return oneProductPayload })
	res := handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{
		"search": "", "category": "đồ bơi",
	}))
	if !gqlIsError(res) || !strings.Contains(gqlResultText(res), "category not found") {
		t.Fatalf("want category not found error, got %s", gqlResultText(res))
	}
	if n := len(searchCalls(stub)); n != 0 {
		t.Fatalf("no product search expected, got %d", n)
	}
}

func TestSearchProductsDropsEmptyCategory(t *testing.T) {
	stub := categoryAwareStub(t, devCategoryTree, func(c gqlCall) string {
		if _, ok := filterCategory(c); ok {
			return emptyProductsPayload
		}
		return oneProductPayload
	})
	res := handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{
		"search": "blazer", "category": "quần",
	}))
	out := gqlDecode(t, res)
	meta, _ := out["search_meta"].(map[string]interface{})
	if meta["category_dropped"] != true || meta["category_note"] == nil {
		t.Fatalf("search_meta = %v, want category_dropped and category_note", meta)
	}
	last := searchCalls(stub)
	if _, ok := filterCategory(last[len(last)-1]); ok {
		t.Fatal("the retry must not carry the category filter")
	}
	if productsTotal(out) != 1 {
		t.Fatalf("total_count = %d, want 1", productsTotal(out))
	}
}

func TestSearchProductsWrongCategoryIDStillFindsProducts(t *testing.T) {
	stub := categoryAwareStub(t, devCategoryTree, func(c gqlCall) string {
		if id, ok := filterCategory(c); ok && id == "54" {
			return emptyProductsPayload
		}
		return oneProductPayload
	})
	res := handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{
		"search": "sơ mi", "category_id": "54",
	}))
	out := gqlDecode(t, res)
	meta, _ := out["search_meta"].(map[string]interface{})
	if meta["category_dropped"] != true {
		t.Fatalf("search_meta = %v, want category_dropped", meta)
	}
}

func TestSearchProductsNoCategoryFallbackWithoutSearch(t *testing.T) {
	stub := categoryAwareStub(t, devCategoryTree, func(gqlCall) string { return emptyProductsPayload })
	res := handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{
		"search": "", "category": "quần",
	}))
	out := gqlDecode(t, res)
	if productsTotal(out) != 0 {
		t.Fatalf("total_count = %d, want 0", productsTotal(out))
	}
	if n := len(searchCalls(stub)); n != 1 {
		t.Fatalf("empty search must not retry without the category, got %d product searches", n)
	}
}

func TestSuggestByBudgetResolvesCategoryAndDrops(t *testing.T) {
	inStock := `{"data":{"products":{"total_count":1,"items":[{"id":1,"sku":"A-1","name":"Áo A","stock_status":"IN_STOCK","url_key":"a","small_image":{"url":"https://img.test/a.jpg","label":"A"},"price_range":{"minimum_price":{"regular_price":{"value":900000,"currency":"VND"},"final_price":{"value":700000,"currency":"VND"},"discount":{"amount_off":200000,"percent_off":22}}}}]}}}`

	t.Run("resolves_name", func(t *testing.T) {
		stub := categoryAwareStub(t, devCategoryTree, func(gqlCall) string { return inStock })
		res := handleMagentoPublicSuggestByBudget(gqlArgs(t, stub.srv.URL, map[string]interface{}{
			"budget": 3000000, "category": "áo nữ",
		}))
		gqlDecode(t, res)
		if id, _ := filterCategory(searchCalls(stub)[0]); id != "4" {
			t.Fatalf("category_id sent = %q, want 4", id)
		}
	})
	t.Run("drops_category_when_nothing_fits", func(t *testing.T) {
		stub := categoryAwareStub(t, devCategoryTree, func(c gqlCall) string {
			if _, ok := filterCategory(c); ok {
				return emptyProductsPayload
			}
			return inStock
		})
		res := handleMagentoPublicSuggestByBudget(gqlArgs(t, stub.srv.URL, map[string]interface{}{
			"budget": 3000000, "category": "quần",
		}))
		out := gqlDecode(t, res)
		if out["category_dropped"] != true {
			t.Fatalf("result = %v, want category_dropped", out)
		}
	})
}
