package tools

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/datumbridge/magento-mcp/internal/magento"
	"github.com/datumbridge/magento-mcp/internal/mcp"
)

const (
	maxCompareProducts   = 4
	minCompareProducts   = 2
	maxStockVariants     = 24
	maxPickupLocations   = 50
	pickupQueryWorkers   = 4
	budgetSearchPageSize = 100
	minBudgetItems       = 4
	maxBudgetItems       = 12
	budgetPerItem        = 1500000.0
	cardCurrency         = "đ"
)

func registerPublicShoppingTools(add toolAdder) {
	add(
		"magento_external_public_get_store_stock",
		"Check which physical stores (Magento pickup locations) have a product in stock, for guest shoppers without authentication via Magento GraphQL. Pass the product `sku`; for a configurable product optionally narrow by `size` and/or `color`, otherwise every size/color variant is checked and each store lists the variants it has. The result has `card` (copy it verbatim into the inventory_check block) plus `stores_in_stock` / `stores_out_of_stock`. Store quantities are not public, so the card shows availability only. Always call magento_external_public_get_product first when the shopper has not given a SKU.",
		publicProps(map[string]interface{}{
			"sku":   map[string]interface{}{"type": "string", "description": "REQUIRED. Product SKU copied exactly from a product result, e.g. \"WF-DR-007\""},
			"size":  map[string]interface{}{"type": "string", "description": "Optional size label to check, e.g. \"M\""},
			"color": map[string]interface{}{"type": "string", "description": "Optional color label to check, e.g. \"Đen\""},
			"city":  map[string]interface{}{"type": "string", "description": "Optional city name; only stores in that city are listed (case-insensitive)"},
		}),
		[]string{"sku"},
		handleMagentoPublicGetStoreStock,
	)

	add(
		"magento_external_public_compare_products",
		"Compare 2 to 4 products side by side for guest shoppers without authentication via Magento GraphQL: price, discount, stock status, colors, sizes and a short summary. Pass `skus` copied from earlier product results. The result has `card` (copy it verbatim into the product_compare block) and `highlights` (lowest price, biggest discount). Never invent SKUs: products not found are listed in `not_found`.",
		publicProps(map[string]interface{}{
			"skus": map[string]interface{}{
				"type":        "array",
				"items":       map[string]interface{}{"type": "string"},
				"description": "REQUIRED. 2 to 4 product SKUs to compare, copied exactly from product results, e.g. [\"WF-DR-007\", \"WF-DR-011\"]. A comma separated string is also accepted.",
			},
		}),
		[]string{"skus"},
		handleMagentoPublicCompareProducts,
	)

	add(
		"magento_external_public_suggest_by_budget",
		"Suggest in-stock products that fit a shopper's budget and total the savings, for guest shoppers without authentication via Magento GraphQL. Pass the `budget` (total VND the shopper wants to spend). The tool searches products priced within the budget, ranks them by discount and picks up to `max_items` different products (more for bigger budgets) whose total stays within the budget and close to it. The result has `card` (copy it verbatim into the budget_offer block) with items, total price, original price, total saved and remaining budget. Totals are computed from store prices; never recompute or invent them.",
		publicProps(map[string]interface{}{
			"budget":      map[string]interface{}{"type": "number", "description": "REQUIRED. Total budget in VND (the shopper's currency), e.g. 3000000"},
			"search":      map[string]interface{}{"type": "string", "description": "Optional product-type keyword (noun) such as \"đầm\", \"áo\", \"chân váy\". Leave empty to look across the catalog or category."},
			"style":       map[string]interface{}{"type": "string", "description": "Optional descriptive words (occasion, style) used with search, same meaning as in magento_external_public_search_products"},
			"category":    map[string]interface{}{"type": "string", "description": "Optional category NAME (e.g. \"áo nữ\", \"Váy & Đầm\") or url_path; resolved to this store's category ID by the tool. Preferred over category_id."},
			"category_id": map[string]interface{}{"type": "string", "description": "Optional Magento category ID of THIS store (from list_categories). IDs differ per store; when both are given, category_id wins."},
			"max_items":   map[string]interface{}{"type": "integer", "description": "How many different products to pick (default grows with the budget: 4 for small budgets up to 12; max 12)"},
		}),
		[]string{"budget"},
		handleMagentoPublicSuggestByBudget,
	)
}

// ---------------------------------------------------------------- helpers

type priceInfo struct {
	final    float64
	regular  float64
	percent  float64
	currency string
}

func asMap(v interface{}) map[string]interface{} {
	m, _ := v.(map[string]interface{})
	return m
}

func asNumber(v interface{}) float64 {
	switch t := v.(type) {
	case float64:
		return t
	case int:
		return float64(t)
	case json.Number:
		f, _ := t.Float64()
		return f
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(t), 64)
		return f
	}
	return 0
}

func itemPrice(item map[string]interface{}) priceInfo {
	var p priceInfo
	min := asMap(asMap(item["price_range"])["minimum_price"])
	if min == nil {
		return p
	}
	final := asMap(min["final_price"])
	regular := asMap(min["regular_price"])
	p.final = asNumber(final["value"])
	p.regular = asNumber(regular["value"])
	if p.regular < p.final {
		p.regular = p.final
	}
	p.percent = asNumber(asMap(min["discount"])["percent_off"])
	if p.percent <= 0 && p.regular > p.final && p.regular > 0 {
		p.percent = (p.regular - p.final) / p.regular * 100
	}
	if c, ok := final["currency"].(string); ok {
		p.currency = c
	}
	return p
}

// formatMoney renders a VND amount with comma thousand separators and no unit,
// the way the chatbox product blocks expect it ("1,035,000").
func formatMoney(v float64) string {
	n := int64(math.Round(v))
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// productCardItem builds one chatbox product entry from a GraphQL product item
// that was already enriched with enrichGraphQLProductItem.
func productCardItem(item map[string]interface{}) map[string]interface{} {
	p := itemPrice(item)
	sku, _ := item["sku"].(string)
	card := map[string]interface{}{
		"id":       sku,
		"sku":      sku,
		"name":     item["name"],
		"price":    formatMoney(p.final),
		"currency": cardCurrency,
	}
	if p.regular > p.final {
		card["originalPrice"] = formatMoney(p.regular)
		if pct := int(math.Round(p.percent)); pct > 0 {
			card["discount"] = fmt.Sprintf("-%d%%", pct)
		}
	}
	if u, _ := item["image_url"].(string); u != "" {
		card["imageUrl"] = u
	}
	if u, _ := item["url"].(string); u != "" {
		card["url"] = u
	}
	return card
}

var htmlTagRe = regexp.MustCompile(`<[^>]*>`)

func plainText(html string, max int) string {
	s := htmlTagRe.ReplaceAllString(html, " ")
	s = strings.NewReplacer("&nbsp;", " ", "&amp;", "&", "&quot;", "\"", "&#39;", "'", "&lt;", "<", "&gt;", ">").Replace(s)
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if max > 0 && len(r) > max {
		return strings.TrimSpace(string(r[:max])) + "…"
	}
	return s
}

func htmlField(item map[string]interface{}, key string) string {
	if m := asMap(item[key]); m != nil {
		if h, ok := m["html"].(string); ok {
			return h
		}
	}
	return ""
}

func stringList(v interface{}) []string {
	var out []string
	if arr, ok := v.([]string); ok {
		return arr
	}
	if arr, ok := v.([]interface{}); ok {
		for _, x := range arr {
			if s := strings.TrimSpace(fmt.Sprint(x)); s != "" {
				out = append(out, s)
			}
		}
	}
	return out
}

func colorNames(item map[string]interface{}) []string {
	var out []string
	if arr, ok := item["colors"].([]map[string]interface{}); ok {
		for _, c := range arr {
			if n, _ := c["name"].(string); n != "" {
				out = append(out, n)
			}
		}
	}
	return out
}

// ----------------------------------------------------- task 9: store stock

type stockVariant struct {
	sku   string
	label string
}

type pickupLocation struct {
	Code    string `json:"pickup_location_code"`
	Name    string `json:"name"`
	City    string `json:"city"`
	Street  string `json:"street"`
	Region  string `json:"region"`
	Phone   string `json:"phone"`
	Country string `json:"country_id"`
}

func (l pickupLocation) address() string {
	var parts []string
	for _, p := range []string{l.Street, l.City, l.Region} {
		if strings.TrimSpace(p) != "" {
			parts = append(parts, strings.TrimSpace(p))
		}
	}
	return strings.Join(parts, ", ")
}

const stockProductQuery = `query StockProduct($sku: String!) {
	products(filter: { sku: { eq: $sku } }) {
		items {
			id
			sku
			name
			stock_status
			url_key
			small_image { url label }
			price_range {
				minimum_price {
					regular_price { value currency }
					final_price { value currency }
					discount { amount_off percent_off }
				}
			}
			... on ConfigurableProduct {
				configurable_options {
					attribute_code
					label
					values { value_index label swatch_data { value } }
				}
				variants {
					attributes { label code value_index }
					product {
						sku
						stock_status
						small_image { url label }
					}
				}
			}
		}
	}
}`

const pickupLocationsQuery = `query PickupLocations($pageSize: Int, $productsInfo: [ProductInfoInput]) {
	pickupLocations(pageSize: $pageSize, productsInfo: $productsInfo) {
		total_count
		items {
			pickup_location_code
			name
			city
			street
			region
			phone
			country_id
		}
	}
}`

func queryPickupLocations(client *magento.GraphQLClient, skus []string) ([]pickupLocation, error) {
	vars := map[string]interface{}{"pageSize": maxPickupLocations}
	if len(skus) > 0 {
		infos := make([]map[string]interface{}, 0, len(skus))
		for _, s := range skus {
			infos = append(infos, map[string]interface{}{"sku": s})
		}
		vars["productsInfo"] = infos
	}
	c, cancel := ctx()
	defer cancel()
	data, err := client.Query(c, pickupLocationsQuery, vars)
	if err != nil {
		return nil, err
	}
	var resp struct {
		PickupLocations struct {
			Items []pickupLocation `json:"items"`
		} `json:"pickupLocations"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("decode pickupLocations response: %w", err)
	}
	return resp.PickupLocations.Items, nil
}

func fetchStockProduct(client *magento.GraphQLClient, sku string) (map[string]interface{}, error) {
	c, cancel := ctx()
	defer cancel()
	data, err := client.Query(c, stockProductQuery, map[string]interface{}{"sku": sku})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Products struct {
			Items []map[string]interface{} `json:"items"`
		} `json:"products"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("decode product response: %w", err)
	}
	if len(resp.Products.Items) == 0 {
		return nil, nil
	}
	item := resp.Products.Items[0]
	enrichGraphQLProductItem(item, client.BaseURL())
	return item, nil
}

// stockVariants lists the sellable variants of a product, narrowed by size and
// color. A product without variants is its own single variant.
func stockVariants(item map[string]interface{}, sku, size, color string) []stockVariant {
	rawVariants, _ := item["variants"].([]interface{})
	if len(rawVariants) == 0 {
		return []stockVariant{{sku: sku}}
	}
	size = strings.ToLower(size)
	color = strings.ToLower(color)
	var out []stockVariant
	for _, rv := range rawVariants {
		vm := asMap(rv)
		prod := asMap(vm["product"])
		vsku, _ := prod["sku"].(string)
		if vsku == "" {
			continue
		}
		var labels []string
		var vSize, vColor string
		for _, ra := range stringAttrs(vm["attributes"]) {
			code := strings.ToLower(ra.code)
			label := strings.TrimSpace(ra.label)
			labels = append(labels, label)
			switch {
			case strings.Contains(code, "size"):
				vSize = strings.ToLower(label)
			case strings.Contains(code, "color"):
				vColor = strings.ToLower(label)
			}
		}
		if size != "" && vSize != size {
			continue
		}
		if color != "" && vColor != color {
			continue
		}
		if st, _ := prod["stock_status"].(string); st == "OUT_OF_STOCK" {
			continue
		}
		out = append(out, stockVariant{sku: vsku, label: strings.Join(labels, " / ")})
		if len(out) >= maxStockVariants {
			break
		}
	}
	return out
}

type attrPair struct{ code, label string }

func stringAttrs(v interface{}) []attrPair {
	var out []attrPair
	arr, _ := v.([]interface{})
	for _, a := range arr {
		am := asMap(a)
		code, _ := am["code"].(string)
		label, _ := am["label"].(string)
		out = append(out, attrPair{code: code, label: label})
	}
	return out
}

func handleMagentoPublicGetStoreStock(args json.RawMessage) map[string]interface{} {
	client, m, err := graphqlClientFrom(args)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}
	sku := strArg(m, "sku")
	if sku == "" {
		return mcp.ToolResultError("sku is required: retry with {\"sku\": \"<product SKU>\"} copied from a product result")
	}
	size := strArg(m, "size")
	color := strArg(m, "color")
	city := strings.ToLower(strArg(m, "city"))

	item, err := fetchStockProduct(client, sku)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}
	variants := []stockVariant{{sku: sku}}
	if item != nil {
		variants = stockVariants(item, sku, size, color)
	}

	allLocations, err := queryPickupLocations(client, nil)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}
	if city != "" {
		filtered := allLocations[:0:0]
		for _, l := range allLocations {
			if strings.Contains(strings.ToLower(l.City), city) {
				filtered = append(filtered, l)
			}
		}
		allLocations = filtered
	}

	result := map[string]interface{}{"sku": sku}
	if size != "" {
		result["size"] = size
	}
	if color != "" {
		result["color"] = color
	}
	if len(allLocations) == 0 {
		result["message"] = "No store with pickup inventory is configured for this request. Do not state any store availability."
		result["stores_in_stock"] = []interface{}{}
		result["stores_out_of_stock"] = []interface{}{}
		return jsonResult(result)
	}

	// stocked[code] lists the variant labels each store has.
	stocked := map[string][]string{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, pickupQueryWorkers)
	var firstErr error
	for _, v := range variants {
		wg.Add(1)
		sem <- struct{}{}
		go func(v stockVariant) {
			defer wg.Done()
			defer func() { <-sem }()
			locs, qerr := queryPickupLocations(client, []string{v.sku})
			mu.Lock()
			defer mu.Unlock()
			if qerr != nil {
				if firstErr == nil {
					firstErr = qerr
				}
				return
			}
			for _, l := range locs {
				stocked[l.Code] = append(stocked[l.Code], v.label)
			}
		}(v)
	}
	wg.Wait()
	if firstErr != nil {
		return mcp.ToolResultError(firstErr.Error())
	}

	inStock := []map[string]interface{}{}
	outOfStock := []map[string]interface{}{}
	for _, l := range allLocations {
		entry := map[string]interface{}{"store": l.Name}
		if addr := l.address(); addr != "" {
			entry["address"] = addr
		}
		if l.Phone != "" {
			entry["phone"] = l.Phone
		}
		labels, ok := stocked[l.Code]
		if !ok {
			outOfStock = append(outOfStock, entry)
			continue
		}
		var named []string
		for _, lb := range labels {
			if lb != "" {
				named = append(named, lb)
			}
		}
		if len(named) > 0 {
			sort.Strings(named)
			entry["variants"] = named
		}
		inStock = append(inStock, entry)
	}

	cardProduct := map[string]interface{}{"sku": sku, "name": sku, "price": "", "currency": cardCurrency}
	if item != nil {
		cardProduct = productCardItem(item)
		if sizes := stringList(item["available_sizes"]); len(sizes) > 0 {
			cardProduct["sizes"] = sizes
		}
		if colors, ok := item["colors"]; ok {
			cardProduct["colors"] = colors
		}
	}
	result["card"] = map[string]interface{}{
		"product": cardProduct,
		"inventory": map[string]interface{}{
			"inStock":    inStock,
			"outOfStock": outOfStock,
		},
	}
	result["stores_in_stock"] = inStock
	result["stores_out_of_stock"] = outOfStock
	result["checked_variants"] = len(variants)
	return jsonResult(result)
}

// ------------------------------------------------------ task 10: compare

const compareProductsQuery = `query CompareProducts($skus: [String]!, $pageSize: Int) {
	products(filter: { sku: { in: $skus } }, pageSize: $pageSize) {
		items {
			id
			sku
			name
			stock_status
			url_key
			small_image { url label }
			short_description { html }
			price_range {
				minimum_price {
					regular_price { value currency }
					final_price { value currency }
					discount { amount_off percent_off }
				}
			}
			... on ConfigurableProduct {
				configurable_options {
					attribute_code
					label
					values { value_index label swatch_data { value } }
				}
				variants {
					attributes { label code value_index }
					product {
						sku
						stock_status
						small_image { url label }
					}
				}
			}
		}
	}
}`

func parseSKUList(m map[string]interface{}) []string {
	var raw []string
	for _, key := range []string{"skus", "sku_list", "products"} {
		v, ok := m[key]
		if !ok || v == nil {
			continue
		}
		if s, ok := v.(string); ok {
			raw = strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ';' || r == '\n' })
		} else {
			raw = stringList(v)
		}
		break
	}
	seen := map[string]bool{}
	var out []string
	for _, s := range raw {
		s = strings.TrimSpace(s)
		if s == "" || seen[strings.ToLower(s)] {
			continue
		}
		seen[strings.ToLower(s)] = true
		out = append(out, s)
	}
	return out
}

func handleMagentoPublicCompareProducts(args json.RawMessage) map[string]interface{} {
	client, m, err := graphqlClientFrom(args)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}
	skus := parseSKUList(m)
	if len(skus) < minCompareProducts {
		return mcp.ToolResultError("skus needs at least 2 different SKUs: retry with {\"skus\": [\"<sku 1>\", \"<sku 2>\"]} copied from product results")
	}
	if len(skus) > maxCompareProducts {
		return mcp.ToolResultError(fmt.Sprintf("skus accepts at most %d SKUs, got %d: keep the products the shopper is deciding between", maxCompareProducts, len(skus)))
	}

	c, cancel := ctx()
	defer cancel()
	data, err := client.Query(c, compareProductsQuery, map[string]interface{}{"skus": skus, "pageSize": maxCompareProducts * 2})
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}
	var resp struct {
		Products struct {
			Items []map[string]interface{} `json:"items"`
		} `json:"products"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return mcp.ToolResultError(fmt.Sprintf("decode products response: %v", err))
	}

	bySKU := map[string]map[string]interface{}{}
	for _, it := range resp.Products.Items {
		enrichGraphQLProductItem(it, client.BaseURL())
		if s, _ := it["sku"].(string); s != "" {
			bySKU[strings.ToLower(s)] = it
		}
	}

	var cards []map[string]interface{}
	var notFound []string
	lowest, biggest := -1, -1
	var lowestPrice, biggestPct float64
	for _, want := range skus {
		it, ok := bySKU[strings.ToLower(want)]
		if !ok {
			notFound = append(notFound, want)
			continue
		}
		card := productCardItem(it)
		p := itemPrice(it)
		card["inStock"] = it["stock_status"] == "IN_STOCK"
		if colors := colorNames(it); len(colors) > 0 {
			card["colors"] = it["colors"]
		}
		if sizes := stringList(it["available_sizes"]); len(sizes) > 0 {
			card["sizes"] = sizes
		}
		if summary := plainText(htmlField(it, "short_description"), 140); summary != "" {
			card["description"] = summary
		}
		cards = append(cards, card)
		idx := len(cards) - 1
		if lowest < 0 || p.final < lowestPrice {
			lowest, lowestPrice = idx, p.final
		}
		if p.percent > biggestPct {
			biggest, biggestPct = idx, p.percent
		}
	}

	result := map[string]interface{}{"requested": skus}
	if len(notFound) > 0 {
		result["not_found"] = notFound
	}
	if len(cards) < minCompareProducts {
		result["message"] = "Fewer than 2 of the requested products were found, so there is nothing to compare. Tell the shopper which SKUs were not found and do not invent a comparison."
		result["products"] = cards
		return jsonResult(result)
	}

	highlights := map[string]interface{}{}
	if lowest >= 0 {
		highlights["lowestPrice"] = cards[lowest]["sku"]
	}
	if biggest >= 0 {
		highlights["biggestDiscount"] = cards[biggest]["sku"]
	}
	result["card"] = map[string]interface{}{
		"products":   cards,
		"highlights": highlights,
	}
	result["highlights"] = highlights
	result["total"] = len(cards)
	return jsonResult(result)
}

// ------------------------------------------------------ task 11: budget

type budgetCandidate struct {
	item  map[string]interface{}
	price priceInfo
}

func (c budgetCandidate) id() string {
	sku, _ := c.item["sku"].(string)
	return sku
}

func (c budgetCandidate) saved() float64 { return c.price.regular - c.price.final }

func handleMagentoPublicSuggestByBudget(args json.RawMessage) map[string]interface{} {
	client, m, err := graphqlClientFrom(args)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}
	budget := floatArg(m, "budget", 0)
	if budget <= 0 {
		return mcp.ToolResultError("budget is required and must be greater than 0: retry with {\"budget\": 3000000}")
	}
	maxItems := intArg(m, "max_items", 0)
	if maxItems <= 0 {
		maxItems = defaultBudgetItemCount(budget)
	}
	if maxItems > maxBudgetItems {
		maxItems = maxBudgetItems
	}

	variables := map[string]interface{}{
		"pageSize":    budgetSearchPageSize,
		"currentPage": 1,
	}
	search := firstStrArg(m, "search", "keyword", "query", "q", "name")
	if search != "" {
		variables["search"] = search
	}
	filter := map[string]interface{}{
		"price": map[string]interface{}{"to": fmt.Sprintf("%.2f", budget)},
	}
	categoryID, categoryMeta := resolveCategoryArg(client, m)
	if categoryID != "" {
		filter["category_id"] = map[string]interface{}{"eq": categoryID}
	}
	variables["filter"] = filter

	style := strArg(m, "style")
	findCandidates := func() ([]budgetCandidate, error) {
		resp, err := runPublicProductSearch(client, variables)
		if err != nil {
			return nil, err
		}
		if search != "" && productsTotal(resp) == 0 {
			plan := planProductSearch(search, style)
			if r, _ := relaxedProductSearch(client, variables, search, plan.relaxed); r != nil {
				resp = r
			}
		}
		var out []budgetCandidate
		for _, it := range productsItems(resp) {
			if st, _ := it["stock_status"].(string); st != "IN_STOCK" {
				continue
			}
			p := itemPrice(it)
			if p.final <= 0 || p.final > budget {
				continue
			}
			out = append(out, budgetCandidate{item: it, price: p})
		}
		return out, nil
	}

	candidates, err := findCandidates()
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}
	categoryDropped := false
	if len(candidates) == 0 && categoryID != "" {
		delete(filter, "category_id")
		if again, err := findCandidates(); err == nil && len(again) > 0 {
			candidates = again
			categoryDropped = true
		}
	}

	result := map[string]interface{}{"budget": formatMoney(budget), "currency": cardCurrency}
	if categoryMeta != nil {
		result["category"] = categoryMeta
	}
	if categoryDropped {
		result["category_dropped"] = true
		result["category_note"] = categoryDroppedNote
	}
	if len(candidates) == 0 {
		result["message"] = "No in-stock product fits this budget. Say so briefly and offer the closest direction; do not invent products or prices."
		result["items"] = []interface{}{}
		return jsonResult(result)
	}

	// Highest discount first, then the larger saving, then the lower price.
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.price.percent != b.price.percent {
			return a.price.percent > b.price.percent
		}
		if a.saved() != b.saved() {
			return a.saved() > b.saved()
		}
		return a.price.final < b.price.final
	})

	var picked []budgetCandidate
	var spent, original float64
	for _, c := range candidates {
		if len(picked) >= maxItems {
			break
		}
		if spent+c.price.final > budget {
			continue
		}
		picked = append(picked, c)
		spent += c.price.final
		original += c.price.regular
	}

	picked, spent, original = useBudgetLeft(picked, candidates, budget)

	items := make([]map[string]interface{}, 0, len(picked))
	for _, c := range picked {
		items = append(items, productCardItem(c.item))
	}
	saved := original - spent
	totals := map[string]interface{}{
		"total":       formatMoney(spent),
		"original":    formatMoney(original),
		"saved":       formatMoney(saved),
		"remaining":   formatMoney(budget - spent),
		"itemCount":   len(items),
		"discountPct": int(math.Round(percentOf(saved, original))),
	}
	card := map[string]interface{}{
		"budget":   formatMoney(budget),
		"currency": cardCurrency,
		"items":    items,
		"totals":   totals,
	}
	if search != "" {
		card["title"] = search
	}
	result["card"] = card
	result["items"] = items
	result["totals"] = totals
	result["candidates_considered"] = len(candidates)
	return jsonResult(result)
}

// defaultBudgetItemCount picks how many products to suggest when the caller did
// not say: about one per 1.5 million, so a large budget gets a fuller set.
func defaultBudgetItemCount(budget float64) int {
	n := int(budget / budgetPerItem)
	if n < minBudgetItems {
		n = minBudgetItems
	}
	if n > maxBudgetItems {
		n = maxBudgetItems
	}
	return n
}

// useBudgetLeft swaps picked products for dearer unpicked ones while the total
// still fits the budget, so the suggestion does not leave most of it unspent.
func useBudgetLeft(picked, candidates []budgetCandidate, budget float64) ([]budgetCandidate, float64, float64) {
	taken := make(map[string]bool, len(picked))
	for _, c := range picked {
		taken[c.id()] = true
	}
	var spent float64
	for _, c := range picked {
		spent += c.price.final
	}
	for {
		bestPick, bestCand := -1, -1
		var bestGain float64
		for i, p := range picked {
			room := budget - spent + p.price.final
			for j, c := range candidates {
				if taken[c.id()] || c.price.final <= p.price.final || c.price.final > room {
					continue
				}
				if gain := c.price.final - p.price.final; gain > bestGain {
					bestPick, bestCand, bestGain = i, j, gain
				}
			}
		}
		if bestPick < 0 {
			break
		}
		old := picked[bestPick]
		taken[old.id()] = false
		taken[candidates[bestCand].id()] = true
		picked[bestPick] = candidates[bestCand]
		spent += bestGain
	}
	var original float64
	for _, c := range picked {
		original += c.price.regular
	}
	return picked, spent, original
}

func percentOf(part, whole float64) float64 {
	if whole <= 0 {
		return 0
	}
	return part / whole * 100
}

// ------------------------------------------------------ task 17: cart view

func numberField(v interface{}) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	}
	return 0
}

// cartViewCard turns a GraphQL cart into the chatbox cart_view block: one row
// per line with quantity and line total, plus the grand total.
func cartViewCard(cart map[string]interface{}) map[string]interface{} {
	if cart == nil {
		return nil
	}
	rawItems, _ := cart["items"].([]interface{})
	items := make([]map[string]interface{}, 0, len(rawItems))
	var sum float64
	var count int
	for _, raw := range rawItems {
		it, _ := raw.(map[string]interface{})
		if it == nil {
			continue
		}
		product, _ := it["product"].(map[string]interface{})
		prices, _ := it["prices"].(map[string]interface{})
		unitObj, _ := prices["price"].(map[string]interface{})
		unit := numberField(unitObj["value"])
		qty := int(numberField(it["quantity"]))
		if qty < 1 {
			qty = 1
		}
		line := unit * float64(qty)
		sum += line
		count += qty
		sku, _ := product["sku"].(string)
		row := map[string]interface{}{
			"id":        sku,
			"sku":       sku,
			"name":      product["name"],
			"price":     formatMoney(unit),
			"quantity":  qty,
			"lineTotal": formatMoney(line),
		}
		if img, _ := product["small_image"].(map[string]interface{}); img != nil {
			if u, _ := img["url"].(string); u != "" {
				row["imageUrl"] = u
			}
		}
		items = append(items, row)
	}
	total := sum
	if p, _ := cart["prices"].(map[string]interface{}); p != nil {
		if gt, _ := p["grand_total"].(map[string]interface{}); gt != nil {
			total = numberField(gt["value"])
		}
	}
	if q := int(numberField(cart["total_quantity"])); q > 0 {
		count = q
	}
	return map[string]interface{}{
		"items":         items,
		"totalQuantity": count,
		"subtotal":      formatMoney(sum),
		"total":         formatMoney(total),
		"currency":      cardCurrency,
	}
}
