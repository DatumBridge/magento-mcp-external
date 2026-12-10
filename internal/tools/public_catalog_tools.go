package tools

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/datumbridge/magento-mcp/internal/magento"
	"github.com/datumbridge/magento-mcp/internal/mcp"
)

func registerPublicCatalogTools(add toolAdder) {
	add(
		"magento_external_public_search_products",
		"Search and list products for guest shoppers without authentication via Magento GraphQL. Supports keyword search, category filter, price range, and returns product attributes with website stock status (IN_STOCK / OUT_OF_STOCK). Always pass `search` with the product-type keyword from the shopper's message (e.g. {\"search\": \"blazer\"}) and put descriptive words in `style` (e.g. {\"search\": \"set chân váy\", \"style\": \"duyên dáng\"}). When the shopper names a color or size, pass it in `color` / `size` (e.g. {\"search\": \"đầm\", \"color\": \"đen\"}): the result then lists the matching child variants (color, size, stock, `variantSku`) instead of only parent products. If no product matches every word, the tool retries with the product-type keywords and reports it in `search_meta`. `search` may be empty only when category / category_id or a price filter is given. To view one product whose SKU is known, call magento_external_public_get_product instead.",
		publicProps(map[string]interface{}{
			"search":       map[string]interface{}{"type": "string", "description": "REQUIRED. Product-type keyword only (noun), e.g. \"blazer\", \"chân váy\", \"set chân váy\", \"sơ mi\". Magento requires EVERY word to match, so put adjectives/occasions (duyên dáng, thanh lịch, đi làm...) in `style` and colors/sizes in `color`/`size`, not here: \"set chân váy duyên dáng\" → {\"search\": \"set chân váy\", \"style\": \"duyên dáng\"}. Never omit this field. Pass \"\" only when filtering purely by category_id or price."},
			"style":        map[string]interface{}{"type": "string", "description": "Optional descriptive words (style, occasion, material; use `color` / `size` for those) such as \"duyên dáng\", \"đi làm\", \"thanh lịch\". They are matched against product name and description; matching items are listed first and flagged matches_style=true."},
			"color":        map[string]interface{}{"type": "string", "description": "Optional. Color the shopper asked for, e.g. \"đen\" or \"Hồng đất\" (several values separated by comma or \"hoặc\"). Keep `search` as the product type only and put the color here, not in `search` or `style`. With `color` and/or `size` each item is one color of a parent product, listing only the matching children (`variants`, `variantSku`, `inStock`). Without both, the tool returns parent products only."},
			"size":         map[string]interface{}{"type": "string", "description": "Optional. Size the shopper asked for, e.g. \"S\", \"size M\", \"free size\", \"38\" (several values separated by comma or \"hoặc\"). Same behavior as `color`: items list only the matching sizes, with their colors."},
			"category":     map[string]interface{}{"type": "string", "description": "Optional. Category NAME as the store shows it or as the shopper says it (e.g. \"áo nữ\", \"Váy & Đầm\", \"Luxury Designer Collection\"), or its url_path. The tool finds the category ID of this store itself, so never guess IDs. If the store has no such category the whole catalog is searched; if the category has no match the tool retries without it (see search_meta.category_dropped)."},
			"category_id":  map[string]interface{}{"type": "string", "description": "Optional Magento category ID of THIS store, only when it came from magento_external_public_list_categories. IDs differ per store: prefer `category`. When both are given, category_id wins."},
			"price_from":   map[string]interface{}{"type": "number", "description": "Minimum price filter"},
			"price_to":     map[string]interface{}{"type": "number", "description": "Maximum price filter"},
			"page_size":    map[string]interface{}{"type": "integer", "description": "Number of products per page (default 20, max 50)"},
			"current_page": map[string]interface{}{"type": "integer", "description": "Current page number (default 1)"},
		}),
		[]string{"search"},
		handleMagentoPublicSearchProducts,
	)

	add(
		"magento_external_public_get_product",
		"Retrieve full product details by SKU for guest shoppers without authentication via Magento GraphQL. Includes description, image gallery, available sizes, colors, and stock status. Use this whenever the shopper's message contains a SKU, e.g. \"Xem chi tiết ... (SKU: WF-TP-004)\".",
		publicProps(map[string]interface{}{
			"sku": map[string]interface{}{"type": "string", "description": "Product SKU copied exactly from the message, e.g. \"WF-TP-004\""},
		}),
		[]string{"sku"},
		handleMagentoPublicGetProduct,
	)

	add(
		"magento_external_public_get_outfit",
		"Retrieve outfit styling recommendations (cross-sell items), similar alternatives (up-sell items), and accessories (related items) for a product SKU without authentication.",
		publicProps(map[string]interface{}{
			"sku": map[string]interface{}{"type": "string", "description": "Product SKU to find styling recommendations for"},
			"type": map[string]interface{}{
				"type":        "string",
				"description": "Recommendation type: 'crosssell' (outfit pairing), 'upsell' (similar items), 'related' (accessories), or 'all' (default)",
				"enum":        []interface{}{"crosssell", "upsell", "related", "all"},
			},
		}),
		[]string{"sku"},
		handleMagentoPublicGetOutfit,
	)

	add(
		"magento_external_public_list_categories",
		"Retrieve category hierarchy for guest shoppers to explore styles and catalog tree without authentication.",
		publicProps(map[string]interface{}{
			"category_id": map[string]interface{}{"type": "string", "description": "Parent category ID (optional, defaults to root catalog)"},
		}),
		nil,
		handleMagentoPublicListCategories,
	)

	add(
		"magento_external_public_create_cart",
		"Create a new empty guest cart for shoppers without authentication via Magento GraphQL. Returns cart_id. Usually not needed: magento_external_public_add_to_cart creates a cart automatically when cart_id is omitted.",
		publicProps(map[string]interface{}{}),
		nil,
		handleMagentoPublicCreateCart,
	)

	add(
		"magento_external_public_add_to_cart",
		"Add a product to a guest cart without authentication via Magento GraphQL. Always pass the product `sku`. Pass `cart_id` to add to an existing cart; when omitted a new guest cart is created and its cart_id is returned.",
		publicProps(map[string]interface{}{
			"sku":     map[string]interface{}{"type": "string", "description": "REQUIRED. SKU of the exact item to add. For a product with colors/sizes, pass the child SKU of the chosen color and size, taken from `variantSku` (or `variants[].sku`) of magento_external_public_search_products when it was searched with color/size, or from magento_external_public_get_product `variants[].product.sku` (e.g. \"WF-ST-008-BLK-S\"); the parent SKU (e.g. \"WF-ST-008\") is rejected with \"You need to choose options for your item\". For a product without options, pass its own SKU. Never build a SKU by hand or send a placeholder such as {{...}} or ${...}: the value must be copied from a search_products or get_product (`variant_skus`) result that you already received; a placeholder is refused with a tool error and no cart is created."},
			"cart_id": map[string]interface{}{"type": "string", "description": "Existing guest cart ID copied from an earlier add_to_cart or create_cart result, e.g. \"hI7SjzOgLImfHKKjdEqCsbWpYP9kTRWk\". Omit only when there is no cart yet: a new one is created and its cart_id is returned."},
			"qty":     map[string]interface{}{"type": "integer", "description": "Quantity to add: a whole number of at least 1. Omit it when the shopper gave no number (default 1). Never send 0 or a negative number; to lower a quantity or remove a product use the update/remove cart item tools."},
		}),
		[]string{"sku"},
		handleMagentoPublicAddToCart,
	)

	add(
		"magento_external_public_update_cart_item",
		"Change the quantity of a product already in a guest cart. Pass `cart_id`, the product `sku` as shown in the cart and the new total `qty` (whole number, at least 1). To remove the product use magento_external_public_remove_cart_item. Returns the updated cart and a `card` to show with a cart_view block.",
		publicProps(map[string]interface{}{
			"cart_id": map[string]interface{}{"type": "string", "description": "REQUIRED. Guest cart ID returned when the cart was created"},
			"sku":     map[string]interface{}{"type": "string", "description": "REQUIRED. SKU of the cart item to change, copied from the cart"},
			"qty":     map[string]interface{}{"type": "integer", "description": "REQUIRED. New total quantity of that item, a whole number of at least 1. E.g. the cart holds 3 and the shopper wants one less: qty 2."},
		}),
		[]string{"cart_id", "sku", "qty"},
		handleMagentoPublicUpdateCartItem,
	)

	add(
		"magento_external_public_remove_cart_item",
		"Remove a product from a guest cart. Pass `cart_id` and the product `sku` as shown in the cart. Returns the updated cart and a `card` to show with a cart_view block.",
		publicProps(map[string]interface{}{
			"cart_id": map[string]interface{}{"type": "string", "description": "REQUIRED. Guest cart ID returned when the cart was created"},
			"sku":     map[string]interface{}{"type": "string", "description": "REQUIRED. SKU of the cart item to remove, copied from the cart"},
		}),
		[]string{"cart_id", "sku"},
		handleMagentoPublicRemoveCartItem,
	)

	add(
		"magento_external_public_get_cart",
		"Retrieve guest cart contents and totals without authentication via Magento GraphQL. Always pass `cart_id` returned by magento_external_public_add_to_cart or magento_external_public_create_cart.",
		publicProps(map[string]interface{}{
			"cart_id": map[string]interface{}{"type": "string", "description": "REQUIRED. Guest cart ID returned when the cart was created"},
		}),
		[]string{"cart_id"},
		handleMagentoPublicGetCart,
	)
}

func handleMagentoPublicSearchProducts(args json.RawMessage) map[string]interface{} {
	client, m, err := graphqlClientFrom(args)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}

	search := firstStrArg(m, "search", "keyword", "query", "q", "name")
	categoryID, categoryMeta := resolveCategoryArg(client, m)
	priceFrom := floatArg(m, "price_from", -1)
	priceTo := floatArg(m, "price_to", -1)
	pageSize := intArg(m, "page_size", 20)
	if pageSize <= 0 || pageSize > 50 {
		pageSize = 20
	}
	vfilter := newVariantFilter(strArg(m, "color"), strArg(m, "size"))
	parentSize := pageSize
	if vfilter.active() {
		parentSize = maxVariantParents
	}
	currentPage := intArg(m, "current_page", 1)
	if currentPage <= 0 {
		currentPage = 1
	}

	if search == "" && categoryID == "" && priceFrom < 0 && priceTo < 0 {
		if categoryMeta != nil {
			b, _ := json.Marshal(categoryMeta)
			if categoryMeta["error"] == true {
				return mcp.ToolResultError("could not read the store's categories: " + string(b) + ". Retry with {\"search\": \"<product keyword from the shopper's message>\"}.")
			}
			return mcp.ToolResultError("category not found on this store: " + string(b) + ". Retry with {\"search\": \"<product keyword from the shopper's message>\"} or another category name.")
		}
		return mcp.ToolResultError("search is required: retry with {\"search\": \"<product keyword from the shopper's message>\"} (or pass category / category_id / price_from / price_to). To view a product by SKU, call magento_external_public_get_product with {\"sku\": \"...\"}")
	}

	variables := map[string]interface{}{
		"pageSize":    parentSize,
		"currentPage": currentPage,
	}
	if search != "" {
		variables["search"] = search
	}

	filter := map[string]interface{}{}
	if categoryID != "" {
		filter["category_id"] = map[string]interface{}{"eq": categoryID}
	}
	if priceFrom >= 0 || priceTo >= 0 {
		priceFilter := map[string]interface{}{}
		if priceFrom >= 0 {
			priceFilter["from"] = fmt.Sprintf("%.2f", priceFrom)
		}
		if priceTo >= 0 {
			priceFilter["to"] = fmt.Sprintf("%.2f", priceTo)
		}
		filter["price"] = priceFilter
	}
	if len(filter) > 0 {
		variables["filter"] = filter
	}

	resp, err := runPublicProductSearch(client, variables)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}
	if search == "" {
		if vfilter.active() {
			meta := map[string]interface{}{}
			if categoryMeta != nil {
				meta["category"] = categoryMeta
			}
			applyVariantFilter(client, resp, meta, vfilter, pageSize, parentSize, currentPage)
			resp["search_meta"] = meta
			return compactJSONResult(resp)
		}
		addInStock(resp)
		if categoryMeta != nil {
			resp["search_meta"] = map[string]interface{}{"category": categoryMeta}
		}
		return jsonResult(resp)
	}

	// Magento full-text search needs every word in the same field, so
	// "set chân váy duyên dáng" finds nothing although "set chân váy" has 9 hits.
	// Relax to the product-type keywords and rank by the descriptive words.
	style := firstStrArg(m, "style", "style_keywords")
	plan := planProductSearch(search, style)
	meta := map[string]interface{}{"requested_search": search, "search_used": search, "relaxed": false}
	if style != "" {
		meta["requested_style"] = style
	}
	if categoryMeta != nil {
		meta["category"] = categoryMeta
	}
	if productsTotal(resp) == 0 {
		if r, used := relaxedProductSearch(client, variables, search, plan.relaxed); r != nil {
			resp = r
			meta["search_used"] = used
			meta["relaxed"] = true
			meta["note"] = fmt.Sprintf("No product matched every word of %q; showing results for %q. Items with matches_style=true also match the descriptive words. Tell the shopper these are the closest matches.", search, used)
		}
	}
	// A wrong or empty category must not hide products: search again without it.
	if productsTotal(resp) == 0 && categoryID != "" {
		delete(filter, "category_id")
		if len(filter) > 0 {
			variables["filter"] = filter
		} else {
			delete(variables, "filter")
		}
		if r, err := runPublicProductSearch(client, variables); err == nil {
			resp = r
			if productsTotal(resp) == 0 {
				if rr, used := relaxedProductSearch(client, variables, search, plan.relaxed); rr != nil {
					resp = rr
					meta["search_used"] = used
					meta["relaxed"] = true
					meta["note"] = fmt.Sprintf("No product matched every word of %q; showing results for %q. Tell the shopper these are the closest matches.", search, used)
				}
			}
			if productsTotal(resp) > 0 {
				meta["category_dropped"] = true
				meta["category_note"] = categoryDroppedNote
			}
		}
	}
	// Without relaxation every item already matched all words of `search`;
	// only an explicit `style` still needs ranking then.
	if len(plan.styleTerms) > 0 && productsTotal(resp) > 0 && (meta["relaxed"] == true || style != "") {
		resp = applyStyleRanking(client, resp, meta, plan.styleTerms, filter, parentSize, currentPage)
	}
	if vfilter.active() {
		applyVariantFilter(client, resp, meta, vfilter, pageSize, parentSize, currentPage)
		resp["search_meta"] = meta
		return compactJSONResult(resp)
	}
	addInStock(resp)
	resp["search_meta"] = meta
	return jsonResult(resp)
}

// applyStyleRanking ranks over the first 50 hits (not just this page) by the
// descriptive words, then trims back to pageSize.
func applyStyleRanking(client *magento.GraphQLClient, resp, meta map[string]interface{}, styleTerms []string, filter map[string]interface{}, pageSize, currentPage int) map[string]interface{} {
	meta["style_terms"] = styleTerms
	if currentPage == 1 && pageSize < 50 && productsTotal(resp) > pageSize {
		wide := map[string]interface{}{"search": meta["search_used"], "pageSize": 50, "currentPage": 1}
		if len(filter) > 0 {
			wide["filter"] = filter
		}
		if r, err := runPublicProductSearch(client, wide); err == nil && productsTotal(r) > 0 {
			resp = r
		}
	}
	meta["style_matched"] = rankByStyle(client, resp, styleTerms, filter)
	trimProductItems(resp, pageSize)
	return resp
}

// relaxedProductSearch tries the fallback queries in order and returns the
// first response that has products.
func relaxedProductSearch(client *magento.GraphQLClient, variables map[string]interface{}, original string, candidates []string) (map[string]interface{}, string) {
	for _, cand := range candidates {
		if strings.EqualFold(cand, original) {
			continue
		}
		vars := map[string]interface{}{}
		for k, v := range variables {
			vars[k] = v
		}
		vars["search"] = cand
		r, err := runPublicProductSearch(client, vars)
		if err == nil && productsTotal(r) > 0 {
			return r, cand
		}
	}
	return nil, ""
}

// productSearchPlan splits a shopper phrase into product-type keywords
// (searched) and descriptive words (used for ranking).
type productSearchPlan struct {
	relaxed    []string
	styleTerms []string
}

// Longest phrases first so "áo sơ mi" wins over "áo".
var productTypePhrases = []string{
	"áo sơ mi", "áo dệt kim", "áo hai dây", "áo khoác", "áo blouse", "áo thun", "áo kiểu", "áo len", "áo gile", "áo vest", "áo polo", "áo croptop",
	"chân váy", "quần âu", "quần tây", "quần jeans", "quần jean", "quần short", "quần culottes", "quần suông", "quần ống rộng", "phụ kiện", "thắt lưng",
	"sơ mi", "blouse", "blazer", "gile", "vest", "croptop", "cardigan", "jumpsuit", "corset", "set", "đầm", "váy", "quần", "áo", "túi", "giày", "khăn",
}

var searchStopwords = map[string]bool{
	"tìm": true, "kiếm": true, "cho": true, "mình": true, "tôi": true, "em": true, "anh": true, "chị": true, "bạn": true, "muốn": true, "cần": true,
	"mua": true, "xem": true, "mẫu": true, "kiểu": true, "đồ": true, "cái": true, "chiếc": true, "một": true, "1": true, "nào": true, "có": true,
	"không": true, "giúp": true, "với": true, "ạ": true, "nhé": true, "nha": true, "shop": true, "gì": true, "các": true, "những": true, "được": true,
	"để": true, "hãy": true, "gợi": true, "ý": true, "thử": true, "ơi": true, "loại": true, "bộ": true,
}

func searchTokens(s string) []string {
	s = strings.ToLower(s)
	s = strings.Map(func(r rune) rune {
		if strings.ContainsRune(",.;:!?\"'()[]{}/\\|", r) {
			return ' '
		}
		return r
	}, s)
	return strings.Fields(s)
}

// matchProductType returns the longest product-type phrase at the start of
// toks and how many tokens it spans.
func matchProductType(toks []string) (string, int) {
	for _, p := range productTypePhrases {
		pt := strings.Fields(p)
		if len(pt) <= len(toks) && strings.Join(toks[:len(pt)], " ") == p {
			return p, len(pt)
		}
	}
	return "", 0
}

func planProductSearch(search, style string) productSearchPlan {
	toks := searchTokens(search)
	var types, rest []string
	for i := 0; i < len(toks); {
		if hit, n := matchProductType(toks[i:]); n > 0 {
			types = append(types, hit)
			i += n
			continue
		}
		if !searchStopwords[toks[i]] {
			rest = append(rest, toks[i])
		}
		i++
	}

	plan := productSearchPlan{}
	if len(types) > 0 {
		plan.styleTerms = append(plan.styleTerms, rest...)
	}
	plan.styleTerms = append(plan.styleTerms, searchTokens(style)...)

	seen := map[string]bool{}
	add := func(q string) {
		q = strings.TrimSpace(q)
		if q != "" && !seen[q] {
			seen[q] = true
			plan.relaxed = append(plan.relaxed, q)
		}
	}
	if len(types) > 0 {
		add(strings.Join(types, " "))
		// Most specific single type first: "chân váy" before "set".
		for i := len(types) - 1; i >= 0; i-- {
			if types[i] != "set" && types[i] != "áo" && types[i] != "quần" {
				add(types[i])
			}
		}
		for _, t := range types {
			add(t)
		}
	} else {
		add(strings.Join(rest, " "))
		// Vietnamese nouns are usually the leading 2 syllables ("chân váy", "đầm").
		if len(rest) > 2 {
			add(strings.Join(rest[:2], " "))
		}
	}
	plan.styleTerms = dedupStrings(plan.styleTerms)
	return plan
}

func dedupStrings(in []string) []string {
	seen := map[string]bool{}
	out := in[:0]
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// styleChunks groups descriptive tokens into Vietnamese compound words
// ("đi tiệc sang trọng" → "đi tiệc", "sang trọng"), at most 3 chunks.
func styleChunks(terms []string) []string {
	if len(terms) <= 2 {
		return []string{strings.Join(terms, " ")}
	}
	var out []string
	for i := 0; i < len(terms) && len(out) < 3; i += 2 {
		end := i + 2
		if end > len(terms) {
			end = len(terms)
		}
		out = append(out, strings.Join(terms[i:end], " "))
	}
	return out
}

// rankByStyle searches each descriptive chunk on its own and intersects by
// SKU. Magento needs all words in the same field, so "chân váy duyên dáng"
// misses a skirt whose name has "chân váy" and description has "duyên dáng".
// Items matching more chunks move to the front with matches_style=true.
func rankByStyle(client *magento.GraphQLClient, resp map[string]interface{}, styleTerms []string, filter map[string]interface{}) int {
	score := map[string]int{}
	for _, chunk := range styleChunks(styleTerms) {
		for _, sku := range styleSKUs(client, chunk, filter) {
			score[sku]++
		}
	}
	items := productsItems(resp)
	sort.SliceStable(items, func(i, j int) bool {
		si, _ := items[i]["sku"].(string)
		sj, _ := items[j]["sku"].(string)
		return score[si] > score[sj]
	})
	matched := 0
	sorted := make([]interface{}, len(items))
	for i, it := range items {
		if sku, _ := it["sku"].(string); score[sku] > 0 {
			it["matches_style"] = true
			matched++
		}
		sorted[i] = it
	}
	if prods, ok := resp["products"].(map[string]interface{}); ok {
		prods["items"] = sorted
	}
	return matched
}

// styleSKUs returns the SKUs matching one descriptive chunk (first 2 pages).
func styleSKUs(client *magento.GraphQLClient, chunk string, filter map[string]interface{}) []string {
	var out []string
	for page := 1; page <= 2; page++ {
		vars := map[string]interface{}{"search": chunk, "pageSize": 50, "currentPage": page}
		if len(filter) > 0 {
			vars["filter"] = filter
		}
		r, err := runPublicProductSearch(client, vars)
		if err != nil {
			break
		}
		for _, it := range productsItems(r) {
			if sku, _ := it["sku"].(string); sku != "" {
				out = append(out, sku)
			}
		}
		if productsTotal(r) <= page*50 {
			break
		}
	}
	return out
}

func trimProductItems(resp map[string]interface{}, n int) {
	prods, _ := resp["products"].(map[string]interface{})
	if items, ok := prods["items"].([]interface{}); ok && len(items) > n {
		prods["items"] = items[:n]
		if pi, ok := prods["page_info"].(map[string]interface{}); ok && n > 0 {
			pi["total_pages"] = (productsTotal(resp) + n - 1) / n
		}
	}
}

func productsItems(resp map[string]interface{}) []map[string]interface{} {
	prods, _ := resp["products"].(map[string]interface{})
	raw, _ := prods["items"].([]interface{})
	out := make([]map[string]interface{}, 0, len(raw))
	for _, it := range raw {
		if m, ok := it.(map[string]interface{}); ok {
			out = append(out, m)
		}
	}
	return out
}

func productsTotal(resp map[string]interface{}) int {
	prods, _ := resp["products"].(map[string]interface{})
	if n, ok := prods["total_count"].(float64); ok {
		return int(n)
	}
	return len(productsItems(resp))
}

func runPublicProductSearch(client *magento.GraphQLClient, variables map[string]interface{}) (map[string]interface{}, error) {
	query := `query SearchProducts($search: String, $filter: ProductAttributeFilterInput, $pageSize: Int, $currentPage: Int) {
		products(search: $search, filter: $filter, pageSize: $pageSize, currentPage: $currentPage) {
			total_count
			page_info {
				current_page
				total_pages
			}
			items {
				id
				sku
				name
				stock_status
				only_x_left_in_stock
				url_key
				small_image {
					url
					label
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
							amount_off
							percent_off
						}
					}
				}
			}
		}
	}`

	c, cancel := ctx()
	defer cancel()

	data, err := client.Query(c, query, variables)
	if err != nil {
		return nil, err
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("decode products response: %w", err)
	}
	if resp == nil {
		resp = map[string]interface{}{}
	}
	enrichGraphQLProductsResponse(resp, client.BaseURL())
	return resp, nil
}

func handleMagentoPublicGetProduct(args json.RawMessage) map[string]interface{} {
	client, m, err := graphqlClientFrom(args)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}

	sku := strArg(m, "sku")
	if sku == "" {
		return mcp.ToolResultError("sku is required")
	}

	query := `query GetProduct($sku: String!) {
		products(filter: { sku: { eq: $sku } }) {
			items {
				id
				sku
				name
				stock_status
				only_x_left_in_stock
				url_key
				description {
					html
				}
				short_description {
					html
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
							amount_off
							percent_off
						}
					}
				}
				media_gallery {
					url
					label
					disabled
				}
				... on ConfigurableProduct {
					configurable_options {
						id
						attribute_id
						label
						attribute_code
						values {
							value_index
							label
							swatch_data {
								value
							}
						}
					}
					variants {
						attributes {
							label
							code
							value_index
						}
						product {
							id
							sku
							name
							stock_status
							url_key
							image {
								url
								label
							}
							small_image {
								url
								label
							}
							media_gallery {
								url
								label
								disabled
							}
							price_range {
								minimum_price {
									final_price {
										value
										currency
									}
								}
							}
						}
					}
				}
			}
		}
	}`

	c, cancel := ctx()
	defer cancel()

	data, err := client.Query(c, query, map[string]interface{}{"sku": sku})
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(data, &resp); err == nil {
		enrichGraphQLProductsResponse(resp, client.BaseURL())
		slimPublicProductsResponse(resp)
		return compactJSONResult(resp)
	}
	return rawResult(data)
}

func handleMagentoPublicGetOutfit(args json.RawMessage) map[string]interface{} {
	client, m, err := graphqlClientFrom(args)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}

	sku := strArg(m, "sku")
	if sku == "" {
		return mcp.ToolResultError("sku is required")
	}

	linkType := strings.ToLower(strArg(m, "type"))
	if linkType == "" {
		linkType = "all"
	}

	query := `query GetOutfit($sku: String!) {
		products(filter: { sku: { eq: $sku } }) {
			items {
				sku
				name
				crosssell_products {
					id
					sku
					name
					stock_status
					url_key
					small_image {
						url
						label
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
						}
					}
				}
				related_products {
					id
					sku
					name
					stock_status
					url_key
					small_image {
						url
						label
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
						}
					}
				}
				upsell_products {
					id
					sku
					name
					stock_status
					url_key
					small_image {
						url
						label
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
						}
					}
				}
			}
		}
	}`

	c, cancel := ctx()
	defer cancel()

	data, err := client.Query(c, query, map[string]interface{}{"sku": sku})
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}

	var resp struct {
		Products struct {
			Items []struct {
				SKU               string                   `json:"sku"`
				Name              string                   `json:"name"`
				CrosssellProducts []map[string]interface{} `json:"crosssell_products"`
				RelatedProducts   []map[string]interface{} `json:"related_products"`
				UpsellProducts    []map[string]interface{} `json:"upsell_products"`
			} `json:"items"`
		} `json:"products"`
	}

	if err := json.Unmarshal(data, &resp); err != nil {
		return rawResult(data)
	}

	if len(resp.Products.Items) == 0 {
		return jsonResult(map[string]interface{}{
			"sku":     sku,
			"message": "Product not found",
			"items":   []interface{}{},
		})
	}

	item := resp.Products.Items[0]
	for _, it := range item.CrosssellProducts {
		enrichGraphQLProductItem(it, client.BaseURL())
	}
	for _, it := range item.RelatedProducts {
		enrichGraphQLProductItem(it, client.BaseURL())
	}
	for _, it := range item.UpsellProducts {
		enrichGraphQLProductItem(it, client.BaseURL())
	}

	result := map[string]interface{}{
		"source_sku":  item.SKU,
		"source_name": item.Name,
	}

	switch linkType {
	case "crosssell":
		result["crosssell_outfit"] = item.CrosssellProducts
		result["total"] = len(item.CrosssellProducts)
	case "upsell":
		result["upsell_alternatives"] = item.UpsellProducts
		result["total"] = len(item.UpsellProducts)
	case "related":
		result["related_accessories"] = item.RelatedProducts
		result["total"] = len(item.RelatedProducts)
	default:
		result["crosssell_outfit"] = item.CrosssellProducts
		result["upsell_alternatives"] = item.UpsellProducts
		result["related_accessories"] = item.RelatedProducts
		result["total"] = len(item.CrosssellProducts) + len(item.UpsellProducts) + len(item.RelatedProducts)
	}

	return jsonResult(result)
}

func handleMagentoPublicListCategories(args json.RawMessage) map[string]interface{} {
	client, m, err := graphqlClientFrom(args)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}

	catID := strArg(m, "category_id")
	variables := map[string]interface{}{}
	query := `query GetCategories {
		categoryList {
			id
			name
			url_path
			product_count
			children {
				id
				name
				url_path
				product_count
				children {
					id
					name
					url_path
					product_count
				}
			}
		}
	}`

	if catID != "" {
		variables["id"] = catID
		query = `query GetCategories($id: String) {
			categoryList(filters: { ids: { eq: $id } }) {
				id
				name
				url_path
				product_count
				children {
					id
					name
					url_path
					product_count
					children {
						id
						name
						url_path
						product_count
					}
				}
			}
		}`
	}

	c, cancel := ctx()
	defer cancel()

	data, err := client.Query(c, query, variables)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}
	return rawResult(data)
}

func createGuestCart(client *magento.GraphQLClient) (string, error) {
	c, cancel := ctx()
	defer cancel()
	data, err := client.Query(c, `mutation CreateCart { createEmptyCart }`, nil)
	if err != nil {
		return "", err
	}
	var resp struct {
		CreateEmptyCart string `json:"createEmptyCart"`
	}
	if err := json.Unmarshal(data, &resp); err != nil || resp.CreateEmptyCart == "" {
		return "", fmt.Errorf("could not create guest cart: %s", string(data))
	}
	return resp.CreateEmptyCart, nil
}

func handleMagentoPublicCreateCart(args json.RawMessage) map[string]interface{} {
	client, _, err := graphqlClientFrom(args)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}
	cartID, err := createGuestCart(client)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}
	return jsonResult(map[string]interface{}{
		"cart_id": cartID,
		"message": "Guest cart created successfully",
	})
}

func handleMagentoPublicAddToCart(args json.RawMessage) map[string]interface{} {
	client, m, err := graphqlClientFrom(args)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}

	sku := strArg(m, "sku")
	if sku == "" {
		return mcp.ToolResultError("sku is required: retry with {\"sku\": \"<product SKU>\"}")
	}
	if !plausibleSKU(sku) {
		return mcp.ToolResultError(fmt.Sprintf("sku %q is not a real SKU (a placeholder or free text was sent): call magento_external_public_get_product for the product, pick the entry of `variant_skus` that matches the shopper's color and size, and retry with that exact value", sku))
	}
	qty, err := wholeQtyArg(m, "qty", 1)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}

	cartID := strArg(m, "cart_id")
	created := false
	if cartID == "" {
		cartID, err = createGuestCart(client)
		if err != nil {
			return mcp.ToolResultError(err.Error())
		}
		created = true
	}

	mutation := `mutation AddToCart($cartId: String!, $cartItems: [CartItemInput!]!) {
		addProductsToCart(cartId: $cartId, cartItems: $cartItems) {
			cart {
				id
				total_quantity
				items {
					id
					quantity
					product {
						sku
						name
					}
					prices {
						price {
							value
							currency
						}
					}
				}
			}
			user_errors {
				message
			}
		}
	}`

	variables := map[string]interface{}{
		"cartId": cartID,
		"cartItems": []map[string]interface{}{
			{"sku": sku, "quantity": qty},
		},
	}

	c, cancel := ctx()
	defer cancel()

	data, err := client.Query(c, mutation, variables)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}

	var resp struct {
		AddProductsToCart struct {
			Cart       map[string]interface{}   `json:"cart"`
			UserErrors []map[string]interface{} `json:"user_errors"`
		} `json:"addProductsToCart"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return rawResult(data)
	}
	result := map[string]interface{}{
		"cart_id":      cartID,
		"cart_created": created,
		"cart":         resp.AddProductsToCart.Cart,
	}
	if len(resp.AddProductsToCart.UserErrors) > 0 {
		result["user_errors"] = resp.AddProductsToCart.UserErrors
	}
	return jsonResult(result)
}

func handleMagentoPublicGetCart(args json.RawMessage) map[string]interface{} {
	client, m, err := graphqlClientFrom(args)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}

	cartID := strArg(m, "cart_id")
	if cartID == "" {
		return mcp.ToolResultError("cart_id is required: retry with {\"cart_id\": \"...\"} from magento_external_public_add_to_cart or magento_external_public_create_cart")
	}

	query := `query GetCart($cartId: String!) {
		cart(cart_id: $cartId) {
			id
			is_virtual
			total_quantity
			items {
				id
				quantity
				product {
					sku
					name
					small_image {
						url
					}
				}
				prices {
					price {
						value
						currency
					}
				}
			}
			prices {
				grand_total {
					value
					currency
				}
			}
		}
	}`

	c, cancel := ctx()
	defer cancel()

	data, err := client.Query(c, query, map[string]interface{}{"cartId": cartID})
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}
	var resp struct {
		Cart map[string]interface{} `json:"cart"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return rawResult(data)
	}
	result := map[string]interface{}{"cart_id": cartID, "cart": resp.Cart}
	if card := cartViewCard(resp.Cart); card != nil {
		result["card"] = card
	}
	return jsonResult(result)
}

func enrichGraphQLProductItem(item map[string]interface{}, baseURL string) {
	if item == nil {
		return
	}
	urlKey, _ := item["url_key"].(string)
	if urlKey != "" {
		item["url"] = formatProductPageURL(baseURL, urlKey)
		item["url_path"] = formatProductPageURL("", urlKey)
	}
	// Enrich top-level image_url from small_image.url if available
	if sm, ok := item["small_image"].(map[string]interface{}); ok {
		if u, ok := sm["url"].(string); ok && u != "" {
			item["image_url"] = u
		}
	}
	if _, hasImg := item["image_url"]; !hasImg {
		if im, ok := item["image"].(map[string]interface{}); ok {
			if u, ok := im["url"].(string); ok && u != "" {
				item["image_url"] = u
			}
		}
	}
	// Enrich variants if configurable
	if variants, ok := item["variants"].([]interface{}); ok {
		for _, v := range variants {
			if vm, ok := v.(map[string]interface{}); ok {
				if vprod, ok := vm["product"].(map[string]interface{}); ok {
					enrichGraphQLProductItem(vprod, baseURL)
				}
			}
		}
	}

	enrichGraphQLConfigurableOptions(item)
}

type gqlColorCollector struct {
	label     string
	vIdx      string
	rawIdx    interface{}
	hexCode   string
	mainImage string
	gallery   []string
	seen      map[string]bool
	vMap      map[string]interface{}
}

func enrichGraphQLConfigurableOptions(item map[string]interface{}) {
	if item == nil {
		return
	}
	rawOpts, ok := item["configurable_options"].([]interface{})
	if !ok || len(rawOpts) == 0 {
		return
	}

	var colorCollectors []*gqlColorCollector
	collectorsByVIdx := make(map[string]*gqlColorCollector)
	collectorsByLabel := make(map[string]*gqlColorCollector)
	var availableColors []string
	var availableSizes []string

	for _, optItem := range rawOpts {
		optMap, ok := optItem.(map[string]interface{})
		if !ok {
			continue
		}
		attrCode := strings.ToLower(fmt.Sprintf("%v", optMap["attribute_code"]))
		attrLabel := strings.ToLower(fmt.Sprintf("%v", optMap["label"]))

		// Size option
		if strings.Contains(attrCode, "size") || strings.Contains(attrLabel, "size") || strings.Contains(attrLabel, "kích thước") {
			if vals, ok := optMap["values"].([]interface{}); ok {
				for _, valItem := range vals {
					if vm, ok := valItem.(map[string]interface{}); ok {
						valLabel := strings.TrimSpace(fmt.Sprintf("%v", vm["label"]))
						if valLabel != "" {
							availableSizes = append(availableSizes, valLabel)
						}
					}
				}
			}
		}

		// Color option
		if strings.Contains(attrCode, "color") || strings.Contains(attrLabel, "color") || strings.Contains(attrLabel, "màu") {
			if vals, ok := optMap["values"].([]interface{}); ok {
				for _, valItem := range vals {
					vm, ok := valItem.(map[string]interface{})
					if !ok {
						continue
					}
					valLabel := strings.TrimSpace(fmt.Sprintf("%v", vm["label"]))
					if valLabel == "" {
						continue
					}
					vIdxStr := fmt.Sprintf("%v", vm["value_index"])

					var swatchHex string
					if sw, ok := vm["swatch_data"].(map[string]interface{}); ok {
						if val, ok := sw["value"].(string); ok && strings.HasPrefix(strings.TrimSpace(val), "#") {
							swatchHex = strings.TrimSpace(val)
						}
					}
					if swatchHex == "" {
						swatchHex = resolveColorHex(valLabel)
					}

					col := &gqlColorCollector{
						label:   valLabel,
						vIdx:    vIdxStr,
						rawIdx:  vm["value_index"],
						hexCode: swatchHex,
						seen:    make(map[string]bool),
						vMap:    vm,
					}
					colorCollectors = append(colorCollectors, col)
					collectorsByVIdx[vIdxStr] = col
					collectorsByLabel[strings.ToLower(valLabel)] = col
					availableColors = append(availableColors, valLabel)
				}
			}
		}
	}

	if len(colorCollectors) == 0 {
		return
	}

	addImage := func(col *gqlColorCollector, url string) {
		clean := strings.TrimSpace(url)
		if clean == "" || col.seen[clean] {
			return
		}
		col.seen[clean] = true
		col.gallery = append(col.gallery, clean)
		if col.mainImage == "" {
			col.mainImage = clean
		}
	}

	// 1. Collect images from variants
	if rawVariants, ok := item["variants"].([]interface{}); ok {
		for _, varItem := range rawVariants {
			varMap, ok := varItem.(map[string]interface{})
			if !ok {
				continue
			}
			var matchedCol *gqlColorCollector
			if attrs, ok := varMap["attributes"].([]interface{}); ok {
				for _, aItem := range attrs {
					if am, ok := aItem.(map[string]interface{}); ok {
						aCode := strings.ToLower(fmt.Sprintf("%v", am["code"]))
						aLabel := strings.ToLower(fmt.Sprintf("%v", am["label"]))
						vIdx := fmt.Sprintf("%v", am["value_index"])
						if col, exists := collectorsByVIdx[vIdx]; exists {
							matchedCol = col
							break
						}
						if strings.Contains(aCode, "color") || strings.Contains(aLabel, "color") || strings.Contains(aLabel, "màu") {
							if col, exists := collectorsByLabel[aLabel]; exists {
								matchedCol = col
								break
							}
						}
					}
				}
			}

			if matchedCol != nil {
				if prodMap, ok := varMap["product"].(map[string]interface{}); ok {
					// small_image
					if sm, ok := prodMap["small_image"].(map[string]interface{}); ok {
						if u, _ := sm["url"].(string); u != "" {
							addImage(matchedCol, u)
						}
					}
					// image
					if im, ok := prodMap["image"].(map[string]interface{}); ok {
						if u, _ := im["url"].(string); u != "" {
							addImage(matchedCol, u)
						}
					}
					// image_url
					if u, _ := prodMap["image_url"].(string); u != "" {
						addImage(matchedCol, u)
					}
					// media_gallery
					if mg, ok := prodMap["media_gallery"].([]interface{}); ok {
						for _, mgItem := range mg {
							if mm, ok := mgItem.(map[string]interface{}); ok {
								if dis, _ := mm["disabled"].(bool); !dis {
									if u, _ := mm["url"].(string); u != "" {
										addImage(matchedCol, u)
									}
								}
							}
						}
					}
				}
			}
		}
	}

	// 2. Collect images from parent media_gallery with matching label or url
	if mg, ok := item["media_gallery"].([]interface{}); ok {
		for _, mgItem := range mg {
			mm, ok := mgItem.(map[string]interface{})
			if !ok {
				continue
			}
			if dis, _ := mm["disabled"].(bool); dis {
				continue
			}
			u, _ := mm["url"].(string)
			if u == "" {
				continue
			}
			lbl := strings.ToLower(fmt.Sprintf("%v", mm["label"]))
			uLower := strings.ToLower(u)
			for _, col := range colorCollectors {
				cLower := strings.ToLower(col.label)
				if (lbl != "" && strings.Contains(lbl, cLower)) || (cLower != "" && strings.Contains(uLower, cLower)) {
					addImage(col, u)
				}
			}
		}
	}

	// 3. Fallback: If only 1 color or a color matches parent context, fallback to item["image_url"]
	parentImg, _ := item["image_url"].(string)
	if parentImg != "" {
		for _, col := range colorCollectors {
			if col.mainImage == "" {
				parentContext := strings.ToLower(fmt.Sprintf("%v %v", item["url_key"], item["name"]))
				if strings.Contains(parentContext, strings.ToLower(col.label)) || len(colorCollectors) == 1 {
					addImage(col, parentImg)
				}
			}
		}
	}

	// 4. Build output arrays
	var colorImages []map[string]interface{}
	var rootColors []map[string]interface{}
	for _, col := range colorCollectors {
		colorImages = append(colorImages, map[string]interface{}{
			"color":       col.label,
			"color_code":  col.hexCode,
			"value_index": col.rawIdx,
			"image_url":   col.mainImage,
			"gallery":     col.gallery,
		})
		rootColors = append(rootColors, map[string]interface{}{
			"name":      col.label,
			"code":      col.hexCode,
			"imageUrl":  col.mainImage,
			"image_url": col.mainImage,
		})
		if col.vMap != nil {
			col.vMap["color_code"] = col.hexCode
			col.vMap["image_url"] = col.mainImage
			col.vMap["imageUrl"] = col.mainImage
			col.vMap["gallery"] = col.gallery
		}
	}

	if len(colorImages) > 0 {
		item["color_images"] = colorImages
	}
	if len(rootColors) > 0 {
		item["colors"] = rootColors
	}
	if len(availableColors) > 0 {
		item["available_colors"] = availableColors
	}
	if len(availableSizes) > 0 {
		item["available_sizes"] = availableSizes
	}
	item["configurable_product_options"] = rawOpts
}

func enrichGraphQLProductsResponse(resp map[string]interface{}, baseURL string) {
	if resp == nil {
		return
	}
	prods, ok := resp["products"].(map[string]interface{})
	if !ok {
		if data, ok := resp["data"].(map[string]interface{}); ok {
			prods, _ = data["products"].(map[string]interface{})
		}
	}
	if prods == nil {
		return
	}
	items, ok := prods["items"].([]interface{})
	if !ok {
		return
	}
	for _, it := range items {
		if itemMap, ok := it.(map[string]interface{}); ok {
			enrichGraphQLProductItem(itemMap, baseURL)
		}
	}
}

// plausibleSKU reports whether s looks like a catalog SKU. A planner that chains
// tools can send an unresolved reference such as
// "{{get_product.variant_sku_for_color_X_size_S}}" or "${sku}"; such a value is
// refused before any cart is created. A SKU has no whitespace, braces, angle
// brackets, "$" or quotes.
func plausibleSKU(s string) bool {
	if s == "" || len(s) > 128 {
		return false
	}
	return !strings.ContainsAny(s, " \t\r\n{}<>$\"'`")
}

// wholeQtyArg reads a quantity that must be a whole number of at least 1.
// A missing value (or null) means def; anything else that is not such a
// number is rejected so a cart is never changed by a guessed quantity.
func wholeQtyArg(m map[string]interface{}, key string, def int) (int, error) {
	bad := fmt.Errorf("%s must be a whole number of at least 1: omit %s to use %d, or ask the shopper how many", key, key, def)
	v, ok := m[key]
	if !ok || v == nil {
		return def, nil
	}
	var f float64
	switch t := v.(type) {
	case float64:
		f = t
	case int:
		f = float64(t)
	case json.Number:
		n, err := t.Float64()
		if err != nil {
			return 0, bad
		}
		f = n
	case string:
		if _, err := fmt.Sscanf(strings.TrimSpace(t), "%g", &f); err != nil {
			return 0, bad
		}
	default:
		return 0, bad
	}
	if f < 1 || f != float64(int(f)) || f > 100000 {
		return 0, bad
	}
	return int(f), nil
}

const cartItemsFields = `
		id
		total_quantity
		items {
			id
			quantity
			product {
				sku
				name
				small_image {
					url
				}
			}
			prices {
				price {
					value
					currency
				}
			}
		}
		prices {
			grand_total {
				value
				currency
			}
		}`

// cartItemUID is how Magento names a cart item in GraphQL: the base64 of its id.
func cartItemUID(id string) string {
	return base64.StdEncoding.EncodeToString([]byte(id))
}

func fetchCart(client *magento.GraphQLClient, cartID string) (map[string]interface{}, error) {
	c, cancel := ctx()
	defer cancel()
	data, err := client.Query(c, `query GetCart($cartId: String!) { cart(cart_id: $cartId) {`+cartItemsFields+`} }`, map[string]interface{}{"cartId": cartID})
	if err != nil {
		return nil, err
	}
	var resp struct {
		Cart map[string]interface{} `json:"cart"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	if resp.Cart == nil {
		return nil, fmt.Errorf("cart not found: use the cart_id returned when the cart was created")
	}
	return resp.Cart, nil
}

// cartItemIDBySKU finds the cart line holding sku. Variant lines carry the
// variant SKU, so the match is case-insensitive on the SKU as the cart shows it.
func cartItemIDBySKU(cart map[string]interface{}, sku string) (string, bool) {
	items, _ := cart["items"].([]interface{})
	for _, raw := range items {
		it, _ := raw.(map[string]interface{})
		product, _ := it["product"].(map[string]interface{})
		got, _ := product["sku"].(string)
		if strings.EqualFold(strings.TrimSpace(got), strings.TrimSpace(sku)) {
			id := fmt.Sprint(it["id"])
			return id, id != "" && id != "<nil>"
		}
	}
	return "", false
}

func cartChangeResult(cartID string, cart map[string]interface{}, userErrors []map[string]interface{}) map[string]interface{} {
	result := map[string]interface{}{"cart_id": cartID, "cart": cart}
	if card := cartViewCard(cart); card != nil {
		result["card"] = card
	}
	if len(userErrors) > 0 {
		result["user_errors"] = userErrors
	}
	return result
}

func cartLineArgs(args json.RawMessage) (*magento.GraphQLClient, map[string]interface{}, string, string, string, map[string]interface{}) {
	client, m, err := graphqlClientFrom(args)
	if err != nil {
		return nil, nil, "", "", "", mcp.ToolResultError(err.Error())
	}
	cartID := strArg(m, "cart_id")
	if cartID == "" {
		return nil, nil, "", "", "", mcp.ToolResultError("cart_id is required: retry with {\"cart_id\": \"...\"} from magento_external_public_add_to_cart")
	}
	sku := strArg(m, "sku")
	if sku == "" {
		return nil, nil, "", "", "", mcp.ToolResultError("sku is required: retry with the SKU of the cart item, as magento_external_public_get_cart shows it")
	}
	cart, err := fetchCart(client, cartID)
	if err != nil {
		return nil, nil, "", "", "", mcp.ToolResultError(err.Error())
	}
	itemID, ok := cartItemIDBySKU(cart, sku)
	if !ok {
		return nil, nil, "", "", "", mcp.ToolResultError("product " + sku + " is not in the cart: nothing was changed")
	}
	return client, m, cartID, sku, itemID, nil
}

func handleMagentoPublicUpdateCartItem(args json.RawMessage) map[string]interface{} {
	client, m, cartID, _, itemID, errRes := cartLineArgs(args)
	if errRes != nil {
		return errRes
	}
	if v, ok := m["qty"]; !ok || v == nil {
		return mcp.ToolResultError("qty is required: the new total quantity, a whole number of at least 1")
	}
	qty, err := wholeQtyArg(m, "qty", 1)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}

	mutation := `mutation UpdateCartItems($input: UpdateCartItemsInput) {
		updateCartItems(input: $input) {
			cart {` + cartItemsFields + `
			}
		}
	}`
	variables := map[string]interface{}{
		"input": map[string]interface{}{
			"cart_id":    cartID,
			"cart_items": []map[string]interface{}{{"cart_item_uid": cartItemUID(itemID), "quantity": qty}},
		},
	}
	c, cancel := ctx()
	defer cancel()
	data, err := client.Query(c, mutation, variables)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}
	var resp struct {
		UpdateCartItems struct {
			Cart map[string]interface{} `json:"cart"`
		} `json:"updateCartItems"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return rawResult(data)
	}
	return jsonResult(cartChangeResult(cartID, resp.UpdateCartItems.Cart, nil))
}

func handleMagentoPublicRemoveCartItem(args json.RawMessage) map[string]interface{} {
	client, _, cartID, _, itemID, errRes := cartLineArgs(args)
	if errRes != nil {
		return errRes
	}

	mutation := `mutation RemoveCartItem($input: RemoveItemFromCartInput) {
		removeItemFromCart(input: $input) {
			cart {` + cartItemsFields + `
			}
		}
	}`
	variables := map[string]interface{}{
		"input": map[string]interface{}{"cart_id": cartID, "cart_item_uid": cartItemUID(itemID)},
	}
	c, cancel := ctx()
	defer cancel()
	data, err := client.Query(c, mutation, variables)
	if err != nil {
		return mcp.ToolResultError(err.Error())
	}
	var resp struct {
		RemoveItemFromCart struct {
			Cart map[string]interface{} `json:"cart"`
		} `json:"removeItemFromCart"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return rawResult(data)
	}
	return jsonResult(cartChangeResult(cartID, resp.RemoveItemFromCart.Cart, nil))
}

// leadingKeysItem marshals a product with the listed keys first, so the
// variants are not pushed past the start of what an agent reads.
type leadingKeysItem struct {
	first []string
	m     map[string]interface{}
}

func (o leadingKeysItem) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	written := map[string]bool{}
	write := func(k string) error {
		v, ok := o.m[k]
		if !ok || written[k] {
			return nil
		}
		if len(written) > 0 {
			buf.WriteByte(',')
		}
		kb, err := json.Marshal(k)
		if err != nil {
			return err
		}
		vb, err := json.Marshal(v)
		if err != nil {
			return err
		}
		buf.Write(kb)
		buf.WriteByte(':')
		buf.Write(vb)
		written[k] = true
		return nil
	}
	for _, k := range o.first {
		if err := write(k); err != nil {
			return nil, err
		}
	}
	rest := make([]string, 0, len(o.m))
	for k := range o.m {
		rest = append(rest, k)
	}
	sort.Strings(rest)
	for _, k := range rest {
		if err := write(k); err != nil {
			return nil, err
		}
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// slimPublicProductsResponse drops what public_get_product repeats after
// enrichment (configurable_product_options equals configurable_options; a
// variant's image, small_image and media_gallery equal its image_url and
// color_images[].gallery), adds a flat variant_skus and puts the variants
// near the start of each item.
func slimPublicProductsResponse(resp map[string]interface{}) {
	prods, ok := resp["products"].(map[string]interface{})
	if !ok {
		if data, ok := resp["data"].(map[string]interface{}); ok {
			prods, _ = data["products"].(map[string]interface{})
		}
	}
	if prods == nil {
		return
	}
	items, ok := prods["items"].([]interface{})
	if !ok {
		return
	}
	for i, it := range items {
		item, ok := it.(map[string]interface{})
		if !ok {
			continue
		}
		delete(item, "configurable_product_options")
		skus := []string{}
		if variants, ok := item["variants"].([]interface{}); ok {
			for _, v := range variants {
				vm, _ := v.(map[string]interface{})
				pm, _ := vm["product"].(map[string]interface{})
				if pm == nil {
					continue
				}
				delete(pm, "image")
				delete(pm, "small_image")
				delete(pm, "media_gallery")
				if sku, _ := pm["sku"].(string); sku != "" {
					skus = append(skus, sku)
				}
			}
		}
		if _, has := item["variants"]; has {
			item["variant_skus"] = skus
		}
		items[i] = leadingKeysItem{first: []string{"sku", "name", "variant_skus", "variants"}, m: item}
	}
}
