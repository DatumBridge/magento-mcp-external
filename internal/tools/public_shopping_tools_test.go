package tools

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

const pickupAll = `{"data":{"pickupLocations":{"total_count":2,"items":[
{"pickup_location_code":"hn","name":"SLAUNCH Hà Nội","city":"Hà Nội","street":"1 Tràng Tiền","region":"Hà Nội","phone":"0123"},
{"pickup_location_code":"hcm","name":"SLAUNCH HCM","city":"Hồ Chí Minh","street":"2 Nguyễn Huệ","region":"HCM","phone":"0456"}]}}}`

const pickupOnlyHN = `{"data":{"pickupLocations":{"total_count":1,"items":[
{"pickup_location_code":"hn","name":"SLAUNCH Hà Nội","city":"Hà Nội","street":"1 Tràng Tiền","region":"Hà Nội","phone":"0123"}]}}}`

const configurableStockPayload = `{"data":{"products":{"items":[{"id":1,"sku":"WF-DR-007","name":"Đầm Test","stock_status":"IN_STOCK","url_key":"dam-test",
"small_image":{"url":"https://img.test/a.jpg"},
"price_range":{"minimum_price":{"regular_price":{"value":1000000,"currency":"VND"},"final_price":{"value":900000,"currency":"VND"},"discount":{"amount_off":100000,"percent_off":10}}},
"configurable_options":[
{"attribute_code":"size","label":"Size","values":[{"value_index":1,"label":"S"},{"value_index":2,"label":"M"}]},
{"attribute_code":"color","label":"Color","values":[{"value_index":10,"label":"Đen"}]}],
"variants":[
{"attributes":[{"label":"S","code":"size","value_index":1},{"label":"Đen","code":"color","value_index":10}],"product":{"sku":"WF-DR-007-S-BLK","stock_status":"IN_STOCK"}},
{"attributes":[{"label":"M","code":"size","value_index":2},{"label":"Đen","code":"color","value_index":10}],"product":{"sku":"WF-DR-007-M-BLK","stock_status":"IN_STOCK"}}]}]}}}`

func storeStockResponder(c gqlCall) (int, string) {
	switch {
	case strings.Contains(c.Query, "StockProduct"):
		return http.StatusOK, configurableStockPayload
	case strings.Contains(c.Query, "PickupLocations"):
		infos, _ := c.Variables["productsInfo"].([]interface{})
		if len(infos) == 0 {
			return http.StatusOK, pickupAll
		}
		first, _ := infos[0].(map[string]interface{})
		if first["sku"] == "WF-DR-007-M-BLK" {
			return http.StatusOK, pickupOnlyHN
		}
		return http.StatusOK, `{"data":{"pickupLocations":{"total_count":0,"items":[]}}}`
	}
	return http.StatusOK, `{"data":{}}`
}

func TestStoreStockSplitsStoresByVariantAvailability(t *testing.T) {
	shoppingTestEnv(t)
	stub := newGQLStub(t, storeStockResponder)
	_, handlers := Register()

	res := handlers["magento_external_public_get_store_stock"](gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "WF-DR-007"}))
	out := gqlDecode(t, res)

	in := out["stores_in_stock"].([]interface{})
	outStock := out["stores_out_of_stock"].([]interface{})
	if len(in) != 1 || len(outStock) != 1 {
		t.Fatalf("want 1 in / 1 out of stock, got %d / %d", len(in), len(outStock))
	}
	if got := in[0].(map[string]interface{})["store"]; got != "SLAUNCH Hà Nội" {
		t.Errorf("in stock store = %v", got)
	}
	if got := outStock[0].(map[string]interface{})["store"]; got != "SLAUNCH HCM" {
		t.Errorf("out of stock store = %v", got)
	}
	variants := in[0].(map[string]interface{})["variants"].([]interface{})
	if len(variants) != 1 || variants[0] != "M / Đen" {
		t.Errorf("variants = %v", variants)
	}
	if out["checked_variants"].(float64) != 2 {
		t.Errorf("checked_variants = %v", out["checked_variants"])
	}
	card := out["card"].(map[string]interface{})
	if card["product"].(map[string]interface{})["price"] != "900,000" {
		t.Errorf("card price = %v", card["product"])
	}
}

func TestStoreStockNarrowsBySizeAndColor(t *testing.T) {
	shoppingTestEnv(t)
	stub := newGQLStub(t, storeStockResponder)
	_, handlers := Register()

	res := handlers["magento_external_public_get_store_stock"](gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "WF-DR-007", "size": "s", "color": "đen"}))
	out := gqlDecode(t, res)
	if out["checked_variants"].(float64) != 1 {
		t.Fatalf("checked_variants = %v, want 1", out["checked_variants"])
	}
	if n := len(out["stores_in_stock"].([]interface{})); n != 0 {
		t.Errorf("size S is nowhere in stock, got %d stores", n)
	}
}

func TestStoreStockCityFilterAndNoLocations(t *testing.T) {
	shoppingTestEnv(t)
	stub := newGQLStub(t, storeStockResponder)
	_, handlers := Register()

	res := handlers["magento_external_public_get_store_stock"](gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "WF-DR-007", "city": "hà nội"}))
	out := gqlDecode(t, res)
	total := len(out["stores_in_stock"].([]interface{})) + len(out["stores_out_of_stock"].([]interface{}))
	if total != 1 {
		t.Errorf("city filter should leave 1 store, got %d", total)
	}

	res = handlers["magento_external_public_get_store_stock"](gqlArgs(t, stub.srv.URL, map[string]interface{}{"sku": "WF-DR-007", "city": "đà nẵng"}))
	out = gqlDecode(t, res)
	if _, ok := out["card"]; ok {
		t.Error("no card expected when no store matches")
	}
	if out["message"] == nil {
		t.Error("message expected when no store matches")
	}
}

func TestStoreStockRequiresSKU(t *testing.T) {
	shoppingTestEnv(t)
	stub := newGQLStub(t, storeStockResponder)
	_, handlers := Register()
	res := handlers["magento_external_public_get_store_stock"](gqlArgs(t, stub.srv.URL, nil))
	if !gqlIsError(res) {
		t.Fatal("expected error for missing sku")
	}
	if len(stub.all()) != 0 {
		t.Error("store must not be called without a sku")
	}
}

const comparePayload = `{"data":{"products":{"items":[
{"id":1,"sku":"A-1","name":"Đầm A","stock_status":"IN_STOCK","url_key":"dam-a","small_image":{"url":"https://img.test/a.jpg"},
 "short_description":{"html":"<p>Đầm <b>xòe</b> nhẹ</p>"},
 "price_range":{"minimum_price":{"regular_price":{"value":1500000,"currency":"VND"},"final_price":{"value":1200000,"currency":"VND"},"discount":{"amount_off":300000,"percent_off":20}}}},
{"id":2,"sku":"B-2","name":"Đầm B","stock_status":"OUT_OF_STOCK","url_key":"dam-b","small_image":{"url":"https://img.test/b.jpg"},
 "short_description":{"html":""},
 "price_range":{"minimum_price":{"regular_price":{"value":900000,"currency":"VND"},"final_price":{"value":900000,"currency":"VND"},"discount":{"amount_off":0,"percent_off":0}}}}]}}}`

func TestCompareProducts(t *testing.T) {
	shoppingTestEnv(t)
	stub := newGQLStub(t, gqlFixed(comparePayload))
	_, handlers := Register()

	res := handlers["magento_external_public_compare_products"](gqlArgs(t, stub.srv.URL, map[string]interface{}{"skus": []string{"A-1", "B-2", "C-3"}}))
	out := gqlDecode(t, res)

	nf := out["not_found"].([]interface{})
	if len(nf) != 1 || nf[0] != "C-3" {
		t.Errorf("not_found = %v", nf)
	}
	card := out["card"].(map[string]interface{})
	products := card["products"].([]interface{})
	if len(products) != 2 {
		t.Fatalf("want 2 products, got %d", len(products))
	}
	a := products[0].(map[string]interface{})
	if a["price"] != "1,200,000" || a["originalPrice"] != "1,500,000" || a["discount"] != "-20%" {
		t.Errorf("product A card = %v", a)
	}
	if a["inStock"] != true || products[1].(map[string]interface{})["inStock"] != false {
		t.Errorf("stock flags wrong: %v / %v", a["inStock"], products[1])
	}
	if a["description"] != "Đầm xòe nhẹ" {
		t.Errorf("description = %v", a["description"])
	}
	h := card["highlights"].(map[string]interface{})
	if h["lowestPrice"] != "B-2" || h["biggestDiscount"] != "A-1" {
		t.Errorf("highlights = %v", h)
	}
}

func TestCompareProductsSKUCountBoundaries(t *testing.T) {
	shoppingTestEnv(t)
	stub := newGQLStub(t, gqlFixed(comparePayload))
	_, handlers := Register()

	cases := []struct {
		name    string
		skus    interface{}
		wantErr bool
	}{
		{"none", nil, true},
		{"one", []string{"A-1"}, true},
		{"duplicates_count_once", []string{"A-1", "a-1"}, true},
		{"two", []string{"A-1", "B-2"}, false},
		{"four", []string{"A-1", "B-2", "C-3", "D-4"}, false},
		{"five", []string{"A-1", "B-2", "C-3", "D-4", "E-5"}, true},
		{"comma_string", "A-1, B-2", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			args := map[string]interface{}{}
			if c.skus != nil {
				args["skus"] = c.skus
			}
			res := handlers["magento_external_public_compare_products"](gqlArgs(t, stub.srv.URL, args))
			if gqlIsError(res) != c.wantErr {
				t.Fatalf("isError = %v, want %v: %s", gqlIsError(res), c.wantErr, gqlResultText(res))
			}
		})
	}
}

func TestCompareProductsTooFewFound(t *testing.T) {
	shoppingTestEnv(t)
	stub := newGQLStub(t, gqlFixed(`{"data":{"products":{"items":[]}}}`))
	_, handlers := Register()
	res := handlers["magento_external_public_compare_products"](gqlArgs(t, stub.srv.URL, map[string]interface{}{"skus": []string{"X-1", "Y-2"}}))
	out := gqlDecode(t, res)
	if _, ok := out["card"]; ok {
		t.Error("no card expected when nothing can be compared")
	}
	if out["message"] == nil {
		t.Error("message expected")
	}
}

func budgetProduct(sku string, final, regular, pct float64, status string) string {
	b, _ := json.Marshal(map[string]interface{}{
		"id": 1, "sku": sku, "name": "P " + sku, "stock_status": status, "url_key": sku,
		"small_image": map[string]interface{}{"url": "https://img.test/" + sku + ".jpg"},
		"price_range": map[string]interface{}{"minimum_price": map[string]interface{}{
			"regular_price": map[string]interface{}{"value": regular, "currency": "VND"},
			"final_price":   map[string]interface{}{"value": final, "currency": "VND"},
			"discount":      map[string]interface{}{"amount_off": regular - final, "percent_off": pct},
		}},
	})
	return string(b)
}

func budgetPayload(items ...string) string {
	return `{"data":{"products":{"total_count":` + strconv.Itoa(len(items)) + `,"page_info":{"current_page":1,"total_pages":1},"items":[` + strings.Join(items, ",") + `]}}}`
}

func TestSuggestByBudgetPicksBestDiscountWithinBudget(t *testing.T) {
	shoppingTestEnv(t)
	payload := budgetPayload(
		budgetProduct("LOW", 500000, 500000, 0, "IN_STOCK"),
		budgetProduct("BIG", 1200000, 1500000, 20, "IN_STOCK"),
		budgetProduct("MID", 800000, 900000, 11.1, "IN_STOCK"),
		budgetProduct("GONE", 100000, 200000, 50, "OUT_OF_STOCK"),
		budgetProduct("OVER", 3500000, 4000000, 12.5, "IN_STOCK"),
	)
	stub := newGQLStub(t, gqlFixed(payload))
	_, handlers := Register()

	res := handlers["magento_external_public_suggest_by_budget"](gqlArgs(t, stub.srv.URL, map[string]interface{}{"budget": 3000000, "search": "đầm"}))
	out := gqlDecode(t, res)

	call := stub.first(t)
	price := call.Variables["filter"].(map[string]interface{})["price"].(map[string]interface{})
	if price["to"] != "3000000.00" {
		t.Errorf("price filter = %v", price)
	}

	card := out["card"].(map[string]interface{})
	items := card["items"].([]interface{})
	var skus []string
	for _, it := range items {
		skus = append(skus, it.(map[string]interface{})["sku"].(string))
	}
	if strings.Join(skus, ",") != "BIG,MID,LOW" {
		t.Fatalf("picked = %v, want BIG,MID,LOW (best discount first, no OUT_OF_STOCK, none over budget)", skus)
	}
	tot := card["totals"].(map[string]interface{})
	if tot["total"] != "2,500,000" || tot["original"] != "2,900,000" || tot["saved"] != "400,000" || tot["remaining"] != "500,000" {
		t.Errorf("totals = %v", tot)
	}
	if tot["itemCount"].(float64) != 3 {
		t.Errorf("itemCount = %v", tot["itemCount"])
	}
}

func TestSuggestByBudgetSkipsItemThatBreaksTotal(t *testing.T) {
	shoppingTestEnv(t)
	payload := budgetPayload(
		budgetProduct("A", 1800000, 2400000, 25, "IN_STOCK"),
		budgetProduct("B", 1500000, 2000000, 25, "IN_STOCK"),
		budgetProduct("C", 900000, 1000000, 10, "IN_STOCK"),
	)
	stub := newGQLStub(t, gqlFixed(payload))
	_, handlers := Register()

	res := handlers["magento_external_public_suggest_by_budget"](gqlArgs(t, stub.srv.URL, map[string]interface{}{"budget": 2800000}))
	card := gqlDecode(t, res)["card"].(map[string]interface{})
	tot := card["totals"].(map[string]interface{})
	if tot["total"] != "2,700,000" {
		t.Errorf("total = %v, want A+C=2,700,000 (B would exceed the budget)", tot["total"])
	}
}

func TestSuggestByBudgetRespectsMaxItems(t *testing.T) {
	shoppingTestEnv(t)
	var items []string
	for _, s := range []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N"} {
		items = append(items, budgetProduct(s, 100000, 120000, 16, "IN_STOCK"))
	}
	stub := newGQLStub(t, gqlFixed(budgetPayload(items...)))
	_, handlers := Register()

	cases := []struct {
		name string
		in   interface{}
		want int
	}{
		{"default", nil, 4},
		{"explicit_2", 2, 2},
		{"zero_uses_default", 0, 4},
		{"above_cap_is_capped", 50, 12},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			args := map[string]interface{}{"budget": 5000000}
			if c.in != nil {
				args["max_items"] = c.in
			}
			res := handlers["magento_external_public_suggest_by_budget"](gqlArgs(t, stub.srv.URL, args))
			got := len(gqlDecode(t, res)["items"].([]interface{}))
			if got != c.want {
				t.Errorf("items = %d, want %d", got, c.want)
			}
		})
	}
}

func TestSuggestByBudgetBigBudgetGetsMoreAndDearerItems(t *testing.T) {
	shoppingTestEnv(t)
	var items []string
	for i, price := range []float64{300000, 320000, 340000, 360000, 380000, 400000, 420000, 440000, 460000, 480000, 500000, 520000, 540000, 560000, 2500000, 3000000} {
		items = append(items, budgetProduct("P"+strconv.Itoa(i), price, price*1.2, 20-float64(i)/2, "IN_STOCK"))
	}
	stub := newGQLStub(t, gqlFixed(budgetPayload(items...)))
	_, handlers := Register()

	res := handlers["magento_external_public_suggest_by_budget"](gqlArgs(t, stub.srv.URL, map[string]interface{}{"budget": 20000000}))
	card := gqlDecode(t, res)["card"].(map[string]interface{})
	tot := card["totals"].(map[string]interface{})
	if n := tot["itemCount"].(float64); n != 12 {
		t.Errorf("itemCount = %v, want 12 for a 20M budget", n)
	}
	if tot["remaining"] == "20,000,000" || tot["total"] == "0" {
		t.Fatalf("totals = %v", tot)
	}
	var spent float64
	for _, it := range card["items"].([]interface{}) {
		p := strings.ReplaceAll(it.(map[string]interface{})["price"].(string), ",", "")
		v, _ := strconv.ParseFloat(p, 64)
		spent += v
	}
	if spent > 20000000 {
		t.Errorf("spent %v is over budget", spent)
	}
	if spent < 8000000 {
		t.Errorf("spent %v: the dearer items should replace cheap ones while they fit", spent)
	}
}

func TestSuggestByBudgetValidationAndEmpty(t *testing.T) {
	shoppingTestEnv(t)
	stub := newGQLStub(t, gqlFixed(budgetPayload(budgetProduct("OVER", 9000000, 9000000, 0, "IN_STOCK"))))
	_, handlers := Register()

	for _, b := range []interface{}{nil, 0, -5} {
		args := map[string]interface{}{}
		if b != nil {
			args["budget"] = b
		}
		res := handlers["magento_external_public_suggest_by_budget"](gqlArgs(t, stub.srv.URL, args))
		if !gqlIsError(res) {
			t.Errorf("budget %v should be rejected", b)
		}
	}
	if len(stub.all()) != 0 {
		t.Error("store must not be called for an invalid budget")
	}

	res := handlers["magento_external_public_suggest_by_budget"](gqlArgs(t, stub.srv.URL, map[string]interface{}{"budget": 1000000}))
	out := gqlDecode(t, res)
	if _, ok := out["card"]; ok {
		t.Error("no card expected when nothing fits")
	}
	if out["message"] == nil {
		t.Error("message expected when nothing fits")
	}
}

func TestFormatMoney(t *testing.T) {
	cases := map[float64]string{0: "0", 999: "999", 1000: "1,000", 1035000: "1,035,000", 1234567.6: "1,234,568", -1500: "-1,500"}
	for in, want := range cases {
		if got := formatMoney(in); got != want {
			t.Errorf("formatMoney(%v) = %q, want %q", in, got, want)
		}
	}
}

func shoppingTestEnv(t *testing.T) {
	t.Helper()
	t.Setenv("MAGENTO_TOOLS", "")
}
