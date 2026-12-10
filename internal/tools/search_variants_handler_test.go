package tools

import (
	"strings"
	"testing"
)

const variantParentsPayload = `{"data":{"products":{"total_count":1,"page_info":{"current_page":1,"total_pages":1},"items":[{"id":1,"sku":"DR-1","name":"Đầm A","stock_status":"IN_STOCK","url_key":"dam-a","small_image":{"url":"https://img/parent.jpg"}}]}}}`

func variantStub(t *testing.T, phase2Status int) *gqlStub {
	t.Helper()
	return newGQLStub(t, func(c gqlCall) (int, string) {
		if strings.Contains(c.Query, "SearchVariants") {
			if phase2Status != 200 {
				return phase2Status, `{"errors":[{"message":"boom"}]}`
			}
			return 200, `{"data":{"products":{"items":[` + dressDetail + `]}}}`
		}
		return 200, variantParentsPayload
	})
}

func TestSearchHandlerColorFilter(t *testing.T) {
	stub := variantStub(t, 200)
	res := handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{
		"search": "đầm", "color": "đen", "page_size": 5,
	}))
	out := gqlDecode(t, res)
	calls := stub.all()
	if len(calls) != 2 {
		t.Fatalf("calls = %d, want 2 (search + variants)", len(calls))
	}
	if calls[0].Variables["pageSize"] != float64(20) {
		t.Errorf("parent search pageSize = %v, want 20", calls[0].Variables["pageSize"])
	}
	if !strings.Contains(calls[1].Query, "... on ConfigurableProduct") {
		t.Errorf("variants query must use the ConfigurableProduct fragment")
	}
	items := out["products"].(map[string]interface{})["items"].([]interface{})
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	e := items[0].(map[string]interface{})
	if e["color"] != "Đen" || e["sku"] != "DR-1" || len(e["variants"].([]interface{})) != 2 {
		t.Errorf("unexpected entry %v", e)
	}
	vf := out["search_meta"].(map[string]interface{})["variant_filter"].(map[string]interface{})
	if vf["parents_checked"] != float64(1) || vf["entries"] != float64(1) {
		t.Errorf("variant_filter = %v", vf)
	}
}

func TestSearchHandlerNoFilterKeepsParents(t *testing.T) {
	stub := variantStub(t, 200)
	res := handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{"search": "đầm"}))
	out := gqlDecode(t, res)
	if n := len(stub.all()); n != 1 {
		t.Fatalf("calls = %d, want 1 without color/size", n)
	}
	if stub.first(t).Variables["pageSize"] != float64(20) {
		t.Errorf("pageSize changed without filter")
	}
	e := out["products"].(map[string]interface{})["items"].([]interface{})[0].(map[string]interface{})
	if e["inStock"] != true {
		t.Errorf("inStock missing: %v", e)
	}
	if _, has := e["variants"]; has {
		t.Errorf("parents only without color/size")
	}
	if e["stock_status"] != "IN_STOCK" || e["image_url"] == nil || e["url"] == nil {
		t.Errorf("existing fields must stay: %v", e)
	}
}

func TestSearchHandlerSizeFilterWithCategoryOnly(t *testing.T) {
	stub := variantStub(t, 200)
	res := handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{
		"search": "", "category_id": "20", "size": "S",
	}))
	out := gqlDecode(t, res)
	items := out["products"].(map[string]interface{})["items"].([]interface{})
	if len(items) != 2 {
		t.Fatalf("items = %d, want 2 colors with size S", len(items))
	}
	if _, ok := out["search_meta"].(map[string]interface{})["variant_filter"]; !ok {
		t.Errorf("search_meta.variant_filter missing on the search=\"\" branch")
	}
}

func TestSearchHandlerVariantQueryFailureFallsBack(t *testing.T) {
	stub := variantStub(t, 500)
	res := handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{
		"search": "đầm", "color": "đen",
	}))
	out := gqlDecode(t, res)
	meta := out["search_meta"].(map[string]interface{})
	vf := meta["variant_filter"].(map[string]interface{})
	if vf["error"] == nil || meta["note"] == nil {
		t.Errorf("error and note expected: %v", meta)
	}
	items := out["products"].(map[string]interface{})["items"].([]interface{})
	if len(items) != 1 || items[0].(map[string]interface{})["sku"] != "DR-1" {
		t.Errorf("parents of phase 1 expected: %v", items)
	}
}

func TestSearchHandlerNoMatchListsAvailable(t *testing.T) {
	stub := variantStub(t, 200)
	res := handleMagentoPublicSearchProducts(gqlArgs(t, stub.srv.URL, map[string]interface{}{
		"search": "đầm", "color": "tím",
	}))
	out := gqlDecode(t, res)
	if len(out["products"].(map[string]interface{})["items"].([]interface{})) != 0 {
		t.Fatalf("items must be empty")
	}
	vf := out["search_meta"].(map[string]interface{})["variant_filter"].(map[string]interface{})
	if len(vf["available_colors"].([]interface{})) != 3 {
		t.Errorf("available_colors = %v", vf["available_colors"])
	}
}
