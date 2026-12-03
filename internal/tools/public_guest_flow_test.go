package tools

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type gqlCall struct {
	Query     string
	Variables map[string]interface{}
}

type gqlStub struct {
	srv   *httptest.Server
	mu    sync.Mutex
	calls []gqlCall
}

func newGQLStub(t *testing.T, respond func(c gqlCall) (int, string)) *gqlStub {
	t.Helper()
	s := &gqlStub{}
	s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Query     string                 `json:"query"`
			Variables map[string]interface{} `json:"variables"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		c := gqlCall{Query: body.Query, Variables: body.Variables}
		s.mu.Lock()
		s.calls = append(s.calls, c)
		s.mu.Unlock()
		status, payload := respond(c)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(payload))
	}))
	t.Cleanup(s.srv.Close)
	return s
}

func (s *gqlStub) all() []gqlCall {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]gqlCall(nil), s.calls...)
}

func (s *gqlStub) first(t *testing.T) gqlCall {
	t.Helper()
	calls := s.all()
	if len(calls) == 0 {
		t.Fatal("expected the store to be called, got no request")
	}
	return calls[0]
}

func gqlArgs(t *testing.T, storeURL string, args map[string]interface{}) json.RawMessage {
	t.Helper()
	if args == nil {
		args = map[string]interface{}{}
	}
	args["store_url"] = storeURL
	raw, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func gqlResultText(res map[string]interface{}) string {
	switch c := res["content"].(type) {
	case []map[string]string:
		if len(c) > 0 {
			return c[0]["text"]
		}
	case []interface{}:
		if len(c) > 0 {
			if m, ok := c[0].(map[string]interface{}); ok {
				return fmt.Sprint(m["text"])
			}
		}
	}
	return ""
}

func gqlIsError(res map[string]interface{}) bool {
	b, _ := res["isError"].(bool)
	return b
}

func gqlDecode(t *testing.T, res map[string]interface{}) map[string]interface{} {
	t.Helper()
	if gqlIsError(res) {
		t.Fatalf("unexpected tool error: %s", gqlResultText(res))
	}
	var out map[string]interface{}
	if err := json.Unmarshal([]byte(gqlResultText(res)), &out); err != nil {
		t.Fatalf("result is not JSON: %v (%s)", err, gqlResultText(res))
	}
	return out
}

func gqlFixed(payload string) func(gqlCall) (int, string) {
	return func(gqlCall) (int, string) { return http.StatusOK, payload }
}

const oneProductPayload = `{"data":{"products":{"total_count":1,"page_info":{"current_page":1,"total_pages":1},"items":[{"id":1,"sku":"BLZ-01","name":"Blazer Basic","stock_status":"IN_STOCK","url_key":"blazer-basic","small_image":{"url":"https://img.test/blz.jpg","label":"Blazer"}}]}}}`

func TestPublicSearchPageSizeBoundaries(t *testing.T) {
	cases := []struct {
		name string
		in   interface{}
		want float64
	}{
		{"page_size_min_minus_1_zero_uses_default", 0, 20},
		{"page_size_negative_uses_default", -1, 20},
		{"page_size_min_is_kept", 1, 1},
		{"page_size_typical_is_kept", 20, 20},
		{"page_size_max_minus_1_is_kept", 49, 49},
		{"page_size_max_is_kept", 50, 50},
		{"page_size_max_plus_1_uses_default", 51, 20},
		{"page_size_as_numeric_string_is_parsed", "10", 10},
		{"page_size_not_a_number_uses_default", "abc", 20},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stub := newGQLStub(t, gqlFixed(oneProductPayload))
			res := handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{
				"search": "blazer", "page_size": tc.in,
			}))
			gqlDecode(t, res)
			if got := stub.first(t).Variables["pageSize"]; got != tc.want {
				t.Fatalf("pageSize sent to Magento = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPublicSearchCurrentPageBoundaries(t *testing.T) {
	cases := []struct {
		name string
		in   interface{}
		want float64
	}{
		{"current_page_zero_uses_first_page", 0, 1},
		{"current_page_negative_uses_first_page", -1, 1},
		{"current_page_one_is_kept", 1, 1},
		{"current_page_three_is_kept", 3, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stub := newGQLStub(t, gqlFixed(oneProductPayload))
			gqlDecode(t, handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{
				"search": "blazer", "current_page": tc.in,
			})))
			if got := stub.first(t).Variables["currentPage"]; got != tc.want {
				t.Fatalf("currentPage sent to Magento = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPublicSearchRequiresSomeCriterion(t *testing.T) {
	cases := []struct {
		name string
		args map[string]interface{}
		ok   bool
	}{
		{"rejects_no_arguments", map[string]interface{}{}, false},
		{"rejects_empty_search", map[string]interface{}{"search": ""}, false},
		{"rejects_whitespace_only_search", map[string]interface{}{"search": "   \t "}, false},
		{"rejects_negative_price_only", map[string]interface{}{"price_from": -1, "price_to": -5}, false},
		{"accepts_search_only", map[string]interface{}{"search": "blazer"}, true},
		{"accepts_category_only", map[string]interface{}{"category_id": "12"}, true},
		{"accepts_price_from_zero_only", map[string]interface{}{"price_from": 0}, true},
		{"accepts_price_to_zero_only", map[string]interface{}{"price_to": 0}, true},
		{"accepts_price_range_only", map[string]interface{}{"price_from": 1000000, "price_to": 2000000}, true},
		{"accepts_keyword_alias", map[string]interface{}{"keyword": "blazer"}, true},
		{"accepts_q_alias", map[string]interface{}{"q": "blazer"}, true},
		{"accepts_name_alias", map[string]interface{}{"name": "blazer"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stub := newGQLStub(t, gqlFixed(oneProductPayload))
			res := handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, tc.args))
			if tc.ok == gqlIsError(res) {
				t.Fatalf("isError=%v, want %v: %s", gqlIsError(res), !tc.ok, gqlResultText(res))
			}
			if !tc.ok {
				if !strings.Contains(gqlResultText(res), "search is required") {
					t.Fatalf("error should ask for search, got: %s", gqlResultText(res))
				}
				if n := len(stub.all()); n != 0 {
					t.Fatalf("rejected input must not reach Magento, got %d requests", n)
				}
			}
		})
	}
}

func TestPublicSearchPriceFilter(t *testing.T) {
	cases := []struct {
		name     string
		args     map[string]interface{}
		wantFrom interface{}
		wantTo   interface{}
	}{
		{"sends_both_bounds_with_two_decimals", map[string]interface{}{"search": "váy", "price_from": 1000000, "price_to": 2000000}, "1000000.00", "2000000.00"},
		{"sends_only_lower_bound", map[string]interface{}{"search": "váy", "price_from": 500000}, "500000.00", nil},
		{"sends_only_upper_bound", map[string]interface{}{"search": "váy", "price_to": 2000000}, nil, "2000000.00"},
		{"zero_lower_bound_is_a_valid_filter", map[string]interface{}{"search": "váy", "price_from": 0}, "0.00", nil},
		{"zero_upper_bound_is_a_valid_filter", map[string]interface{}{"search": "váy", "price_to": 0}, nil, "0.00"},
		{"equal_bounds_are_kept", map[string]interface{}{"search": "váy", "price_from": 990000, "price_to": 990000}, "990000.00", "990000.00"},
		{"fractional_price_is_rounded_to_two_decimals", map[string]interface{}{"search": "váy", "price_to": 99.999}, nil, "100.00"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stub := newGQLStub(t, gqlFixed(oneProductPayload))
			gqlDecode(t, handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, tc.args)))
			filter, _ := stub.first(t).Variables["filter"].(map[string]interface{})
			price, _ := filter["price"].(map[string]interface{})
			if price["from"] != tc.wantFrom || price["to"] != tc.wantTo {
				t.Fatalf("price filter = %v, want from=%v to=%v", price, tc.wantFrom, tc.wantTo)
			}
		})
	}
}

func TestPublicSearchNegativePriceBoundsAreNotFiltered(t *testing.T) {
	stub := newGQLStub(t, gqlFixed(oneProductPayload))
	gqlDecode(t, handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{
		"search": "blazer", "price_from": -1, "price_to": -1,
	})))
	if _, has := stub.first(t).Variables["filter"]; has {
		t.Fatalf("negative bounds must not create a filter: %v", stub.first(t).Variables)
	}
}

func TestPublicSearchCategoryFilterIsSent(t *testing.T) {
	stub := newGQLStub(t, gqlFixed(oneProductPayload))
	gqlDecode(t, handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{"category_id": "12"})))
	filter, _ := stub.first(t).Variables["filter"].(map[string]interface{})
	cat, _ := filter["category_id"].(map[string]interface{})
	if cat["eq"] != "12" {
		t.Fatalf("category filter = %v", filter)
	}
	if _, has := stub.first(t).Variables["search"]; has {
		t.Fatalf("empty search must not be sent: %v", stub.first(t).Variables)
	}
}

func TestPublicSearchEnrichesItems(t *testing.T) {
	stub := newGQLStub(t, gqlFixed(oneProductPayload))
	out := gqlDecode(t, handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{"search": "blazer"})))
	items := out["products"].(map[string]interface{})["items"].([]interface{})
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	item := items[0].(map[string]interface{})
	if item["image_url"] != "https://img.test/blz.jpg" {
		t.Errorf("image_url = %v", item["image_url"])
	}
	if u, _ := item["url"].(string); !strings.Contains(u, "blazer-basic") {
		t.Errorf("url should carry url_key, got %v", item["url"])
	}
	if item["stock_status"] != "IN_STOCK" {
		t.Errorf("stock_status = %v", item["stock_status"])
	}
}

func TestPublicSearchNoResultsIsNotAnError(t *testing.T) {
	stub := newGQLStub(t, gqlFixed(`{"data":{"products":{"total_count":0,"items":[],"page_info":{"current_page":1,"total_pages":0}}}}`))
	out := gqlDecode(t, handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{"search": "zzzxxx", "current_page": 99})))
	items := out["products"].(map[string]interface{})["items"].([]interface{})
	if len(items) != 0 {
		t.Fatalf("expected empty items, got %v", items)
	}
}

func TestPublicSearchSpecialAndLongInputDoesNotFail(t *testing.T) {
	cases := map[string]string{
		"vietnamese_diacritics":  "áo khoác dạ ấm áp",
		"quotes_and_backslash":   `blazer "đen" \ 'nữ'`,
		"graphql_like_text":      "{ products { items { sku } } }",
		"emoji_and_symbols":      "váy 👗 <script>alert(1)</script>",
		"five_hundred_character": strings.Repeat("a", 500),
	}
	for name, search := range cases {
		t.Run(name, func(t *testing.T) {
			stub := newGQLStub(t, gqlFixed(oneProductPayload))
			res := handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{"search": search}))
			gqlDecode(t, res)
			if got := stub.first(t).Variables["search"]; got != search {
				t.Fatalf("search must be sent as a variable unchanged, got %q want %q", got, search)
			}
			if strings.Contains(stub.first(t).Query, search) && len(search) > 10 {
				t.Fatalf("user text must never be spliced into the query string")
			}
		})
	}
}

func TestPublicSearchStoreErrorsAreReported(t *testing.T) {
	cases := map[string]func(gqlCall) (int, string){
		"http_500":       func(gqlCall) (int, string) { return 500, `{"message":"boom"}` },
		"graphql_errors": gqlFixed(`{"data":null,"errors":[{"message":"internal server error"}]}`),
		"invalid_json":   gqlFixed(`not json`),
	}
	for name, respond := range cases {
		t.Run(name, func(t *testing.T) {
			stub := newGQLStub(t, respond)
			res := handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{"search": "blazer"}))
			if !gqlIsError(res) {
				t.Fatalf("expected isError for %s, got %s", name, gqlResultText(res))
			}
		})
	}
}

func TestPublicSearchWithoutStoreURLIsReported(t *testing.T) {
	t.Setenv("MAGENTO_BASE_URL", "")
	res := handleMagentoPublicSearchProducts(json.RawMessage(`{"search":"blazer"}`))
	if !gqlIsError(res) || !strings.Contains(gqlResultText(res), "store_url is required") {
		t.Fatalf("expected store_url error, got %s", gqlResultText(res))
	}
}

func TestPublicGetProduct(t *testing.T) {
	const payload = `{"data":{"products":{"items":[{"id":10,"sku":"WF-DR-010","name":"Đầm peplum Iris","stock_status":"OUT_OF_STOCK","only_x_left_in_stock":1,"url_key":"dam-peplum-iris","price_range":{"minimum_price":{"regular_price":{"value":1990000,"currency":"VND"},"final_price":{"value":1592000,"currency":"VND"},"discount":{"amount_off":398000,"percent_off":20}}}}]}}}`

	t.Run("sends_sku_as_variable_and_keeps_price_discount_and_stock", func(t *testing.T) {
		stub := newGQLStub(t, gqlFixed(payload))
		out := gqlDecode(t, handleMagentoPublicGetProduct(gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "WF-DR-010"})))
		if got := stub.first(t).Variables["sku"]; got != "WF-DR-010" {
			t.Fatalf("sku variable = %v", got)
		}
		item := out["products"].(map[string]interface{})["items"].([]interface{})[0].(map[string]interface{})
		if item["stock_status"] != "OUT_OF_STOCK" || item["only_x_left_in_stock"].(float64) != 1 {
			t.Errorf("stock fields lost: %v", item)
		}
		mp := item["price_range"].(map[string]interface{})["minimum_price"].(map[string]interface{})
		if mp["regular_price"].(map[string]interface{})["value"].(float64) != 1990000 ||
			mp["final_price"].(map[string]interface{})["value"].(float64) != 1592000 {
			t.Errorf("price fields lost: %v", mp)
		}
		if mp["discount"].(map[string]interface{})["percent_off"].(float64) != 20 {
			t.Errorf("discount lost: %v", mp)
		}
		if u, _ := item["url"].(string); !strings.Contains(u, "dam-peplum-iris") {
			t.Errorf("url not enriched: %v", item["url"])
		}
	})

	t.Run("rejects_missing_empty_and_blank_sku_without_calling_store", func(t *testing.T) {
		for _, args := range []map[string]interface{}{{}, {"sku": ""}, {"sku": "   "}} {
			stub := newGQLStub(t, gqlFixed(payload))
			res := handleMagentoPublicGetProduct(gqlArgs(t, stub.srv.URL, args))
			if !gqlIsError(res) || !strings.Contains(gqlResultText(res), "sku is required") {
				t.Fatalf("args %v: expected sku error, got %s", args, gqlResultText(res))
			}
			if len(stub.all()) != 0 {
				t.Fatalf("args %v: Magento must not be called", args)
			}
		}
	})

	t.Run("unknown_sku_returns_empty_items_not_an_error", func(t *testing.T) {
		stub := newGQLStub(t, gqlFixed(`{"data":{"products":{"items":[]}}}`))
		out := gqlDecode(t, handleMagentoPublicGetProduct(gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "NOPE"})))
		items := out["products"].(map[string]interface{})["items"].([]interface{})
		if len(items) != 0 {
			t.Fatalf("expected no items, got %v", items)
		}
	})

	t.Run("store_error_is_reported", func(t *testing.T) {
		stub := newGQLStub(t, func(gqlCall) (int, string) { return 502, "bad gateway" })
		if res := handleMagentoPublicGetProduct(gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "X"})); !gqlIsError(res) {
			t.Fatalf("expected error, got %s", gqlResultText(res))
		}
	})
}

const outfitPayload = `{"data":{"products":{"items":[{"sku":"BLZ-01","name":"Áo khoác Blazer",
"crosssell_products":[{"id":2,"sku":"PNT-01","name":"Quần tây","stock_status":"IN_STOCK","url_key":"quan-tay"},{"id":3,"sku":"SHR-01","name":"Áo sơ mi","stock_status":"IN_STOCK"}],
"related_products":[{"id":4,"sku":"BAG-01","name":"Túi xách","stock_status":"IN_STOCK"}],
"upsell_products":[{"id":5,"sku":"BLZ-02","name":"Blazer dạ","stock_status":"OUT_OF_STOCK"}]}]}}}`

func TestPublicGetOutfitTypes(t *testing.T) {
	cases := []struct {
		name      string
		typ       interface{}
		wantKeys  []string
		wantAbsnt []string
		wantTotal float64
	}{
		{"type_omitted_returns_all_groups", nil, []string{"crosssell_outfit", "upsell_alternatives", "related_accessories"}, nil, 4},
		{"type_all_returns_all_groups", "all", []string{"crosssell_outfit", "upsell_alternatives", "related_accessories"}, nil, 4},
		{"type_crosssell_returns_only_outfit", "crosssell", []string{"crosssell_outfit"}, []string{"upsell_alternatives", "related_accessories"}, 2},
		{"type_upsell_returns_only_alternatives", "upsell", []string{"upsell_alternatives"}, []string{"crosssell_outfit", "related_accessories"}, 1},
		{"type_related_returns_only_accessories", "related", []string{"related_accessories"}, []string{"crosssell_outfit", "upsell_alternatives"}, 1},
		{"type_is_case_insensitive", "CrossSell", []string{"crosssell_outfit"}, []string{"upsell_alternatives"}, 2},
		{"unknown_type_falls_back_to_all", "banana", []string{"crosssell_outfit", "upsell_alternatives", "related_accessories"}, nil, 4},
		{"empty_type_falls_back_to_all", "", []string{"crosssell_outfit", "upsell_alternatives", "related_accessories"}, nil, 4},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stub := newGQLStub(t, gqlFixed(outfitPayload))
			args := map[string]interface{}{"sku": "BLZ-01"}
			if tc.typ != nil {
				args["type"] = tc.typ
			}
			out := gqlDecode(t, handleMagentoPublicGetOutfit(gqlArgs(t, stub.srv.URL, args)))
			for _, k := range tc.wantKeys {
				if _, ok := out[k]; !ok {
					t.Errorf("missing %s in %v", k, out)
				}
			}
			for _, k := range tc.wantAbsnt {
				if _, ok := out[k]; ok {
					t.Errorf("%s must be absent for type %v", k, tc.typ)
				}
			}
			if out["total"].(float64) != tc.wantTotal {
				t.Errorf("total = %v, want %v", out["total"], tc.wantTotal)
			}
			if out["source_sku"] != "BLZ-01" {
				t.Errorf("source_sku = %v", out["source_sku"])
			}
		})
	}
}

func TestPublicGetOutfitEdgeCases(t *testing.T) {
	t.Run("rejects_missing_sku", func(t *testing.T) {
		stub := newGQLStub(t, gqlFixed(outfitPayload))
		res := handleMagentoPublicGetOutfit(gqlArgs(t, stub.srv.URL, nil))
		if !gqlIsError(res) || len(stub.all()) != 0 {
			t.Fatalf("expected sku error without calling store, got %s", gqlResultText(res))
		}
	})

	t.Run("unknown_sku_says_product_not_found", func(t *testing.T) {
		stub := newGQLStub(t, gqlFixed(`{"data":{"products":{"items":[]}}}`))
		out := gqlDecode(t, handleMagentoPublicGetOutfit(gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "NOPE"})))
		if out["message"] != "Product not found" {
			t.Fatalf("message = %v", out["message"])
		}
		if items := out["items"].([]interface{}); len(items) != 0 {
			t.Fatalf("items = %v", items)
		}
	})

	t.Run("product_without_links_has_zero_total", func(t *testing.T) {
		stub := newGQLStub(t, gqlFixed(`{"data":{"products":{"items":[{"sku":"BLZ-09","name":"Blazer","crosssell_products":[],"related_products":[],"upsell_products":[]}]}}}`))
		out := gqlDecode(t, handleMagentoPublicGetOutfit(gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "BLZ-09"})))
		if out["total"].(float64) != 0 {
			t.Fatalf("total = %v", out["total"])
		}
	})

	t.Run("links_are_enriched_with_page_url", func(t *testing.T) {
		stub := newGQLStub(t, gqlFixed(outfitPayload))
		out := gqlDecode(t, handleMagentoPublicGetOutfit(gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "BLZ-01", "type": "crosssell"})))
		first := out["crosssell_outfit"].([]interface{})[0].(map[string]interface{})
		if u, _ := first["url"].(string); !strings.Contains(u, "quan-tay") {
			t.Fatalf("url not enriched: %v", first)
		}
	})
}

func TestPublicCreateCart(t *testing.T) {
	t.Run("returns_cart_id", func(t *testing.T) {
		stub := newGQLStub(t, gqlFixed(`{"data":{"createEmptyCart":"cart-abc"}}`))
		out := gqlDecode(t, handleMagentoPublicCreateCart(gqlArgs(t, stub.srv.URL, nil)))
		if out["cart_id"] != "cart-abc" {
			t.Fatalf("cart_id = %v", out["cart_id"])
		}
	})
	t.Run("empty_cart_id_from_store_is_an_error", func(t *testing.T) {
		stub := newGQLStub(t, gqlFixed(`{"data":{"createEmptyCart":""}}`))
		if res := handleMagentoPublicCreateCart(gqlArgs(t, stub.srv.URL, nil)); !gqlIsError(res) {
			t.Fatalf("expected error, got %s", gqlResultText(res))
		}
	})
	t.Run("store_failure_is_an_error", func(t *testing.T) {
		stub := newGQLStub(t, gqlFixed(`{"data":null,"errors":[{"message":"cart service down"}]}`))
		if res := handleMagentoPublicCreateCart(gqlArgs(t, stub.srv.URL, nil)); !gqlIsError(res) {
			t.Fatalf("expected error, got %s", gqlResultText(res))
		}
	})
}

func cartStore(t *testing.T, addPayload string) *gqlStub {
	t.Helper()
	return newGQLStub(t, func(c gqlCall) (int, string) {
		if strings.Contains(c.Query, "createEmptyCart") {
			return 200, `{"data":{"createEmptyCart":"new-cart"}}`
		}
		return 200, addPayload
	})
}

const addOKPayload = `{"data":{"addProductsToCart":{"cart":{"id":"cart-1","total_quantity":1,"items":[{"id":"7","quantity":1,"product":{"sku":"WF-SK-013","name":"Chân váy"},"prices":{"price":{"value":790000,"currency":"VND"}}}]},"user_errors":[]}}}`

func lastAddItem(t *testing.T, stub *gqlStub) map[string]interface{} {
	t.Helper()
	calls := stub.all()
	for i := len(calls) - 1; i >= 0; i-- {
		if items, ok := calls[i].Variables["cartItems"].([]interface{}); ok && len(items) == 1 {
			return items[0].(map[string]interface{})
		}
	}
	t.Fatal("no addProductsToCart call recorded")
	return nil
}

func TestPublicAddToCartQuantityBoundaries(t *testing.T) {
	cases := []struct {
		name    string
		qty     interface{}
		want    float64
		wantErr bool
	}{
		{"qty_omitted_defaults_to_one", nil, 1, false},
		{"qty_zero_is_rejected", 0, 0, true},
		{"qty_negative_is_rejected", -1, 0, true},
		{"qty_one_is_kept", 1, 1, false},
		{"qty_two_is_kept", 2, 2, false},
		{"qty_large_is_passed_to_store", 1000, 1000, false},
		{"qty_fraction_is_rejected", 1.5, 0, true},
		{"qty_tiny_positive_fraction_is_rejected", 0.5, 0, true},
		{"qty_whole_float_is_kept", 3.0, 3, false},
		{"qty_numeric_string_is_parsed", "3", 3, false},
		{"qty_text_is_rejected", "hai", 0, true},
		{"qty_empty_string_is_rejected", "", 0, true},
		{"qty_bool_is_rejected", true, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stub := cartStore(t, addOKPayload)
			args := map[string]interface{}{"sku": "WF-SK-013", "cart_id": "cart-1"}
			if tc.qty != nil {
				args["qty"] = tc.qty
			}
			res := handleMagentoPublicAddToCart(gqlArgs(t, stub.srv.URL, args))
			if tc.wantErr {
				if !gqlIsError(res) {
					t.Fatalf("expected error, got %s", gqlResultText(res))
				}
				if len(stub.all()) != 0 {
					t.Fatalf("cart must not be touched, got %d calls", len(stub.all()))
				}
				return
			}
			gqlDecode(t, res)
			if got := lastAddItem(t, stub)["quantity"]; got != tc.want {
				t.Fatalf("quantity sent = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPublicAddToCartRejectedQtyDoesNotCreateCart(t *testing.T) {
	stub := cartStore(t, addOKPayload)
	res := handleMagentoPublicAddToCart(gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "WF-SK-013", "qty": 0}))
	if !gqlIsError(res) || len(stub.all()) != 0 {
		t.Fatalf("expected error without any store call, got %s (%d calls)", gqlResultText(res), len(stub.all()))
	}
}

const twoLineCartPayload = `{"data":{"cart":{"id":"cart-1","total_quantity":3,"items":[` +
	`{"id":"7","quantity":2,"product":{"sku":"WF-SK-013","name":"Chân váy","small_image":{"url":"https://img.test/a.jpg"}},"prices":{"price":{"value":790000,"currency":"VND"}}},` +
	`{"id":"9","quantity":1,"product":{"sku":"WF-DR-005","name":"Đầm","small_image":{"url":"https://img.test/b.jpg"}},"prices":{"price":{"value":1181000,"currency":"VND"}}}],` +
	`"prices":{"grand_total":{"value":2761000,"currency":"VND"}}}}}`

const oneLineCartChange = `{"data":{"%s":{"cart":{"id":"cart-1","total_quantity":1,"items":[` +
	`{"id":"9","quantity":1,"product":{"sku":"WF-DR-005","name":"Đầm","small_image":{"url":"https://img.test/b.jpg"}},"prices":{"price":{"value":1181000,"currency":"VND"}}}],` +
	`"prices":{"grand_total":{"value":1181000,"currency":"VND"}}}}}}`

func cartEditStore(t *testing.T, mutation string) *gqlStub {
	t.Helper()
	return newGQLStub(t, func(c gqlCall) (int, string) {
		if strings.Contains(c.Query, mutation) {
			return 200, fmt.Sprintf(oneLineCartChange, mutation)
		}
		return 200, twoLineCartPayload
	})
}

func lastCall(t *testing.T, stub *gqlStub, contains string) gqlCall {
	t.Helper()
	calls := stub.all()
	for i := len(calls) - 1; i >= 0; i-- {
		if strings.Contains(calls[i].Query, contains) {
			return calls[i]
		}
	}
	t.Fatalf("no %s call recorded", contains)
	return gqlCall{}
}

func TestPublicUpdateCartItem(t *testing.T) {
	t.Run("sets_new_quantity_for_the_line_with_that_sku", func(t *testing.T) {
		stub := cartEditStore(t, "updateCartItems")
		out := gqlDecode(t, handleMagentoPublicUpdateCartItem(gqlArgs(t, stub.srv.URL, map[string]interface{}{"cart_id": "cart-1", "sku": "wf-sk-013", "qty": 1})))
		in := lastCall(t, stub, "updateCartItems").Variables["input"].(map[string]interface{})
		line := in["cart_items"].([]interface{})[0].(map[string]interface{})
		if in["cart_id"] != "cart-1" || line["cart_item_uid"] != "Nw==" || line["quantity"] != float64(1) {
			t.Fatalf("input = %v", in)
		}
		card, _ := out["card"].(map[string]interface{})
		if card == nil || card["totalQuantity"] != float64(1) {
			t.Fatalf("card = %v", out["card"])
		}
	})
	t.Run("qty_is_required", func(t *testing.T) {
		stub := cartEditStore(t, "updateCartItems")
		res := handleMagentoPublicUpdateCartItem(gqlArgs(t, stub.srv.URL, map[string]interface{}{"cart_id": "cart-1", "sku": "WF-SK-013"}))
		if !gqlIsError(res) {
			t.Fatalf("expected error, got %s", gqlResultText(res))
		}
	})
	for name, qty := range map[string]interface{}{"zero": 0, "negative": -2, "fraction": 1.5, "text": "hai"} {
		t.Run("qty_"+name+"_is_rejected_without_changing_cart", func(t *testing.T) {
			stub := cartEditStore(t, "updateCartItems")
			res := handleMagentoPublicUpdateCartItem(gqlArgs(t, stub.srv.URL, map[string]interface{}{"cart_id": "cart-1", "sku": "WF-SK-013", "qty": qty}))
			if !gqlIsError(res) {
				t.Fatalf("expected error, got %s", gqlResultText(res))
			}
			for _, c := range stub.all() {
				if strings.Contains(c.Query, "updateCartItems") {
					t.Fatalf("cart must not be changed")
				}
			}
		})
	}
	t.Run("sku_not_in_cart_is_an_error_and_changes_nothing", func(t *testing.T) {
		stub := cartEditStore(t, "updateCartItems")
		res := handleMagentoPublicUpdateCartItem(gqlArgs(t, stub.srv.URL, map[string]interface{}{"cart_id": "cart-1", "sku": "NOPE", "qty": 1}))
		if !gqlIsError(res) || !strings.Contains(gqlResultText(res), "not in the cart") {
			t.Fatalf("got %s", gqlResultText(res))
		}
		for _, c := range stub.all() {
			if strings.Contains(c.Query, "updateCartItems") {
				t.Fatalf("cart must not be changed")
			}
		}
	})
	t.Run("missing_cart_id_or_sku_is_an_error", func(t *testing.T) {
		stub := cartEditStore(t, "updateCartItems")
		for _, a := range []map[string]interface{}{{"sku": "WF-SK-013", "qty": 1}, {"cart_id": "cart-1", "qty": 1}} {
			if res := handleMagentoPublicUpdateCartItem(gqlArgs(t, stub.srv.URL, a)); !gqlIsError(res) {
				t.Fatalf("expected error for %v", a)
			}
		}
		if len(stub.all()) != 0 {
			t.Fatalf("store must not be called")
		}
	})
}

func TestPublicRemoveCartItem(t *testing.T) {
	t.Run("removes_the_line_with_that_sku", func(t *testing.T) {
		stub := cartEditStore(t, "removeItemFromCart")
		out := gqlDecode(t, handleMagentoPublicRemoveCartItem(gqlArgs(t, stub.srv.URL, map[string]interface{}{"cart_id": "cart-1", "sku": "WF-SK-013"})))
		in := lastCall(t, stub, "removeItemFromCart").Variables["input"].(map[string]interface{})
		if in["cart_id"] != "cart-1" || in["cart_item_uid"] != "Nw==" {
			t.Fatalf("input = %v", in)
		}
		card, _ := out["card"].(map[string]interface{})
		if card == nil || len(card["items"].([]interface{})) != 1 {
			t.Fatalf("card = %v", out["card"])
		}
	})
	t.Run("sku_not_in_cart_is_an_error_and_changes_nothing", func(t *testing.T) {
		stub := cartEditStore(t, "removeItemFromCart")
		res := handleMagentoPublicRemoveCartItem(gqlArgs(t, stub.srv.URL, map[string]interface{}{"cart_id": "cart-1", "sku": "NOPE"}))
		if !gqlIsError(res) {
			t.Fatalf("expected error, got %s", gqlResultText(res))
		}
		for _, c := range stub.all() {
			if strings.Contains(c.Query, "removeItemFromCart") {
				t.Fatalf("cart must not be changed")
			}
		}
	})
	t.Run("unknown_cart_is_an_error", func(t *testing.T) {
		stub := newGQLStub(t, gqlFixed(`{"data":{"cart":null}}`))
		res := handleMagentoPublicRemoveCartItem(gqlArgs(t, stub.srv.URL, map[string]interface{}{"cart_id": "zzz", "sku": "WF-SK-013"}))
		if !gqlIsError(res) {
			t.Fatalf("expected error, got %s", gqlResultText(res))
		}
	})
}

func TestPublicAddToCartCartHandling(t *testing.T) {
	t.Run("existing_cart_id_is_reused_and_no_cart_is_created", func(t *testing.T) {
		stub := cartStore(t, addOKPayload)
		out := gqlDecode(t, handleMagentoPublicAddToCart(gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "WF-SK-013", "cart_id": "cart-1"})))
		calls := stub.all()
		if len(calls) != 1 || calls[0].Variables["cartId"] != "cart-1" {
			t.Fatalf("expected one add call on cart-1, got %+v", calls)
		}
		if out["cart_created"] != false || out["cart_id"] != "cart-1" {
			t.Fatalf("result = %v", out)
		}
	})

	t.Run("missing_cart_id_creates_a_cart_then_adds", func(t *testing.T) {
		stub := cartStore(t, addOKPayload)
		out := gqlDecode(t, handleMagentoPublicAddToCart(gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "WF-SK-013"})))
		calls := stub.all()
		if len(calls) != 2 || !strings.Contains(calls[0].Query, "createEmptyCart") || calls[1].Variables["cartId"] != "new-cart" {
			t.Fatalf("expected create then add on new-cart, got %+v", calls)
		}
		if out["cart_created"] != true || out["cart_id"] != "new-cart" {
			t.Fatalf("result = %v", out)
		}
	})

	t.Run("blank_cart_id_is_treated_as_missing", func(t *testing.T) {
		stub := cartStore(t, addOKPayload)
		out := gqlDecode(t, handleMagentoPublicAddToCart(gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "WF-SK-013", "cart_id": "  "})))
		if out["cart_created"] != true {
			t.Fatalf("blank cart_id should create a cart: %v", out)
		}
	})

	t.Run("cart_creation_failure_stops_before_adding", func(t *testing.T) {
		stub := newGQLStub(t, gqlFixed(`{"data":null,"errors":[{"message":"cannot create"}]}`))
		res := handleMagentoPublicAddToCart(gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "WF-SK-013"}))
		if !gqlIsError(res) {
			t.Fatalf("expected error, got %s", gqlResultText(res))
		}
		if n := len(stub.all()); n != 1 {
			t.Fatalf("expected only the create call, got %d calls", n)
		}
	})
}

func TestPublicAddToCartRejectsPlaceholderSKU(t *testing.T) {
	for name, sku := range map[string]string{
		"template_reference": "{{get_product_astrid.variant_sku_for_color_Nâu_mocha_size_S}}",
		"dollar_reference":   "${get_product.sku}",
		"angle_placeholder":  "<variant sku>",
		"free_text":          "Quần tây Astrid nâu mocha size S",
		"quoted":             "\"WF-TR-001-MOC-S\"",
	} {
		t.Run(name, func(t *testing.T) {
			stub := cartStore(t, addOKPayload)
			res := handleMagentoPublicAddToCart(gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": sku}))
			if !gqlIsError(res) || !strings.Contains(gqlResultText(res), "variant_skus") {
				t.Fatalf("expected placeholder error, got %s", gqlResultText(res))
			}
			if len(stub.all()) != 0 {
				t.Fatal("Magento must not be called (not even to create a cart)")
			}
		})
	}

	t.Run("real_variant_sku_is_accepted", func(t *testing.T) {
		stub := cartStore(t, addOKPayload)
		gqlDecode(t, handleMagentoPublicAddToCart(gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "WF-TR-001-MOC-S", "cart_id": "cart-1"})))
		if got := lastAddItem(t, stub)["sku"]; got != "WF-TR-001-MOC-S" {
			t.Fatalf("sku sent = %v", got)
		}
	})
}

func TestPublicAddToCartValidation(t *testing.T) {
	for name, args := range map[string]map[string]interface{}{
		"rejects_missing_sku": {},
		"rejects_empty_sku":   {"sku": ""},
		"rejects_blank_sku":   {"sku": "   "},
	} {
		t.Run(name, func(t *testing.T) {
			stub := cartStore(t, addOKPayload)
			res := handleMagentoPublicAddToCart(gqlArgs(t, stub.srv.URL, args))
			if !gqlIsError(res) || !strings.Contains(gqlResultText(res), "sku is required") {
				t.Fatalf("expected sku error, got %s", gqlResultText(res))
			}
			if len(stub.all()) != 0 {
				t.Fatal("Magento must not be called (not even to create a cart)")
			}
		})
	}
}

func TestPublicAddToCartStoreRefusals(t *testing.T) {
	cases := map[string]string{
		"out_of_stock":            `{"data":{"addProductsToCart":{"cart":{"id":"cart-1","total_quantity":0,"items":[]},"user_errors":[{"message":"Product that you are trying to add is not available."}]}}}`,
		"requested_qty_not_avail": `{"data":{"addProductsToCart":{"cart":{"id":"cart-1","total_quantity":0,"items":[]},"user_errors":[{"message":"The requested qty is not available"}]}}}`,
		"configurable_no_options": `{"data":{"addProductsToCart":{"cart":{"id":"cart-1","total_quantity":0,"items":[]},"user_errors":[{"message":"You need to choose options for your item."}]}}}`,
	}
	for name, payload := range cases {
		t.Run(name+"_is_surfaced_as_user_errors", func(t *testing.T) {
			stub := cartStore(t, payload)
			out := gqlDecode(t, handleMagentoPublicAddToCart(gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "WF-SK-013", "cart_id": "cart-1"})))
			errs, _ := out["user_errors"].([]interface{})
			if len(errs) != 1 {
				t.Fatalf("user_errors must be returned to the agent, got %v", out)
			}
			cart := out["cart"].(map[string]interface{})
			if cart["total_quantity"].(float64) != 0 {
				t.Fatalf("cart must be unchanged: %v", cart)
			}
		})
	}

	t.Run("success_has_no_user_errors_field", func(t *testing.T) {
		stub := cartStore(t, addOKPayload)
		out := gqlDecode(t, handleMagentoPublicAddToCart(gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "WF-SK-013", "cart_id": "cart-1"})))
		if _, has := out["user_errors"]; has {
			t.Fatalf("unexpected user_errors: %v", out)
		}
		if out["cart"].(map[string]interface{})["total_quantity"].(float64) != 1 {
			t.Fatalf("cart = %v", out["cart"])
		}
	})

	t.Run("invalid_or_expired_cart_is_an_error", func(t *testing.T) {
		stub := cartStore(t, `{"data":null,"errors":[{"message":"Could not find a cart with ID \"bad\""}]}`)
		res := handleMagentoPublicAddToCart(gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "WF-SK-013", "cart_id": "bad"}))
		if !gqlIsError(res) || !strings.Contains(gqlResultText(res), "Could not find a cart") {
			t.Fatalf("expected cart error, got %s", gqlResultText(res))
		}
	})
}

func TestPublicGetCart(t *testing.T) {
	const cartPayload = `{"data":{"cart":{"id":"cart-1","is_virtual":false,"total_quantity":3,"items":[{"id":"7","quantity":2,"product":{"sku":"A","name":"Áo","small_image":{"url":"https://img.test/a.jpg"}},"prices":{"price":{"value":500000,"currency":"VND"}}},{"id":"8","quantity":1,"product":{"sku":"B","name":"Quần","small_image":{"url":"https://img.test/b.jpg"}},"prices":{"price":{"value":700000,"currency":"VND"}}}],"prices":{"grand_total":{"value":1700000,"currency":"VND"}}}}}`

	t.Run("returns_items_quantity_and_grand_total", func(t *testing.T) {
		stub := newGQLStub(t, gqlFixed(cartPayload))
		out := gqlDecode(t, handleMagentoPublicGetCart(gqlArgs(t, stub.srv.URL, map[string]interface{}{"cart_id": "cart-1"})))
		if stub.first(t).Variables["cartId"] != "cart-1" {
			t.Fatalf("cartId variable = %v", stub.first(t).Variables["cartId"])
		}
		cart := out["cart"].(map[string]interface{})
		if cart["total_quantity"].(float64) != 3 || len(cart["items"].([]interface{})) != 2 {
			t.Fatalf("cart = %v", cart)
		}
		gt := cart["prices"].(map[string]interface{})["grand_total"].(map[string]interface{})
		if gt["value"].(float64) != 1700000 || gt["currency"] != "VND" {
			t.Fatalf("grand_total = %v", gt)
		}
		card := out["card"].(map[string]interface{})
		rows := card["items"].([]interface{})
		first := rows[0].(map[string]interface{})
		if len(rows) != 2 || first["sku"] != "A" || first["quantity"].(float64) != 2 || first["lineTotal"] != "1,000,000" {
			t.Fatalf("card rows = %v", rows)
		}
		if card["total"] != "1,700,000" || card["totalQuantity"].(float64) != 3 {
			t.Fatalf("card totals = %v", card)
		}
	})

	t.Run("empty_cart_has_zero_quantity_and_no_items", func(t *testing.T) {
		stub := newGQLStub(t, gqlFixed(`{"data":{"cart":{"id":"cart-2","is_virtual":false,"total_quantity":0,"items":[],"prices":{"grand_total":{"value":0,"currency":"VND"}}}}}`))
		out := gqlDecode(t, handleMagentoPublicGetCart(gqlArgs(t, stub.srv.URL, map[string]interface{}{"cart_id": "cart-2"})))
		cart := out["cart"].(map[string]interface{})
		if cart["total_quantity"].(float64) != 0 || len(cart["items"].([]interface{})) != 0 {
			t.Fatalf("cart = %v", cart)
		}
	})

	t.Run("rejects_missing_empty_and_blank_cart_id", func(t *testing.T) {
		for _, args := range []map[string]interface{}{{}, {"cart_id": ""}, {"cart_id": "  "}} {
			stub := newGQLStub(t, gqlFixed(cartPayload))
			res := handleMagentoPublicGetCart(gqlArgs(t, stub.srv.URL, args))
			if !gqlIsError(res) || !strings.Contains(gqlResultText(res), "cart_id is required") {
				t.Fatalf("args %v: got %s", args, gqlResultText(res))
			}
			if len(stub.all()) != 0 {
				t.Fatalf("args %v: Magento must not be called", args)
			}
		}
	})

	t.Run("unknown_or_expired_cart_is_an_error_and_leaks_nothing", func(t *testing.T) {
		stub := newGQLStub(t, gqlFixed(`{"data":null,"errors":[{"message":"Could not find a cart with ID \"nope\""}]}`))
		res := handleMagentoPublicGetCart(gqlArgs(t, stub.srv.URL, map[string]interface{}{"cart_id": "nope"}))
		if !gqlIsError(res) {
			t.Fatalf("expected error, got %s", gqlResultText(res))
		}
		if strings.Contains(gqlResultText(res), "grand_total") {
			t.Fatalf("error must not carry cart data: %s", gqlResultText(res))
		}
	})

	t.Run("cart_id_is_sent_as_variable_not_spliced_into_query", func(t *testing.T) {
		stub := newGQLStub(t, gqlFixed(cartPayload))
		evil := `x") { id } } mutation { evil`
		gqlDecode(t, handleMagentoPublicGetCart(gqlArgs(t, stub.srv.URL, map[string]interface{}{"cart_id": evil})))
		if strings.Contains(stub.first(t).Query, "evil") || stub.first(t).Variables["cartId"] != evil {
			t.Fatalf("cart_id must only travel as a variable: %+v", stub.first(t))
		}
	})
}

func TestPlanProductSearch(t *testing.T) {
	cases := []struct {
		name      string
		search    string
		style     string
		wantRelax []string
		wantStyle []string
	}{
		{"splits_type_from_style", "chân váy duyên dáng", "", []string{"chân váy"}, []string{"duyên", "dáng"}},
		{"longest_phrase_wins", "áo sơ mi thanh lịch", "", []string{"áo sơ mi"}, []string{"thanh", "lịch"}},
		{"explicit_style_is_appended", "blazer", "đi làm", []string{"blazer"}, []string{"đi", "làm"}},
		{"stopwords_are_dropped", "tìm cho mình đầm", "", []string{"đầm"}, nil},
		{"punctuation_is_ignored", "váy, đen!", "", []string{"váy"}, []string{"đen"}},
		{"is_case_insensitive", "ĐẦM Dạ Hội", "", []string{"đầm"}, []string{"dạ", "hội"}},
		{"duplicate_style_words_are_removed", "váy đen", "đen", []string{"váy"}, []string{"đen"}},
		{"empty_input_gives_empty_plan", "", "", nil, nil},
		{"only_stopwords_gives_empty_plan", "tìm cho mình", "", nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plan := planProductSearch(tc.search, tc.style)
			if strings.Join(plan.relaxed, "|") != strings.Join(tc.wantRelax, "|") {
				t.Errorf("relaxed = %v, want %v", plan.relaxed, tc.wantRelax)
			}
			if strings.Join(plan.styleTerms, "|") != strings.Join(tc.wantStyle, "|") {
				t.Errorf("styleTerms = %v, want %v", plan.styleTerms, tc.wantStyle)
			}
		})
	}
}

func TestStyleChunksBoundaries(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want string
	}{
		{"empty_gives_one_empty_chunk", nil, ""},
		{"one_term", []string{"a"}, "a"},
		{"two_terms_stay_together", []string{"a", "b"}, "a b"},
		{"three_terms_split_two_and_one", []string{"a", "b", "c"}, "a b|c"},
		{"six_terms_make_three_chunks", []string{"a", "b", "c", "d", "e", "f"}, "a b|c d|e f"},
		{"seven_terms_are_capped_at_three_chunks", []string{"a", "b", "c", "d", "e", "f", "g"}, "a b|c d|e f"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := strings.Join(styleChunks(tc.in), "|"); got != tc.want {
				t.Fatalf("styleChunks(%v) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestTrimProductItemsBoundaries(t *testing.T) {
	mk := func(n int) map[string]interface{} {
		items := make([]interface{}, n)
		for i := range items {
			items[i] = map[string]interface{}{"sku": fmt.Sprint(i)}
		}
		return map[string]interface{}{"products": map[string]interface{}{
			"total_count": float64(n), "items": items, "page_info": map[string]interface{}{"total_pages": float64(1)},
		}}
	}
	cases := []struct {
		name      string
		have, cut int
		wantItems int
	}{
		{"keeps_all_when_exactly_at_limit", 5, 5, 5},
		{"keeps_all_when_below_limit", 4, 5, 4},
		{"cuts_one_over_limit", 6, 5, 5},
		{"cuts_to_one", 3, 1, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := mk(tc.have)
			trimProductItems(resp, tc.cut)
			got := len(resp["products"].(map[string]interface{})["items"].([]interface{}))
			if got != tc.wantItems {
				t.Fatalf("items = %d, want %d", got, tc.wantItems)
			}
		})
	}
}

func TestProductsTotalFallsBackToItemCount(t *testing.T) {
	withTotal := map[string]interface{}{"products": map[string]interface{}{"total_count": float64(7), "items": []interface{}{}}}
	if got := productsTotal(withTotal); got != 7 {
		t.Errorf("total_count must win, got %d", got)
	}
	noTotal := map[string]interface{}{"products": map[string]interface{}{"items": []interface{}{map[string]interface{}{"sku": "A"}}}}
	if got := productsTotal(noTotal); got != 1 {
		t.Errorf("without total_count use item count, got %d", got)
	}
	if got := productsTotal(map[string]interface{}{}); got != 0 {
		t.Errorf("empty response = %d, want 0", got)
	}
}
