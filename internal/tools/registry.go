package tools

import (
	"strings"

	"github.com/datumbridge/magento-mcp/internal/mcp"
	registrydocs "github.com/datumbridge/magento-mcp/registry_docs"
)

var toolOutputs = map[string]string{
	// Products
	"magento_external_list_products":               "items, total_count",
	"magento_external_get_product":                 "id, sku, name, price, image_url, status, visibility, type_id, custom_attributes",
	"magento_external_create_product":              "id, sku, name, price, status, type_id",
	"magento_external_update_product":              "id, sku, name, price, status",
	"magento_external_delete_product":              "",
	"magento_external_list_product_types":          "name, label",
	"magento_external_get_product_import_template": "format, filename, file_base64, fields_guide",
	"magento_external_import_create_products":      "total_rows, offset, limit, processed_count, has_more, next_offset, created_count, failed_count, failed_items, warnings",
	"magento_external_import_update_products":      "total_rows, offset, limit, processed_count, has_more, next_offset, updated_count, failed_count, failed_items, warnings",
	"magento_external_get_media_import_status":     "is_running, total_queued, completed, failed, pending, warnings, last_started_at, last_completed_at",
	"magento_external_get_related_products":        "source_sku, link_type, items, total_count",
	// Public / Guest Storefront (GraphQL No-Auth)
	"magento_external_public_search_products":      "products, search_meta",
	"magento_external_public_get_product":          "products",
	"magento_external_public_get_outfit":           "source_sku, source_name, crosssell_outfit, upsell_alternatives, related_accessories, total",
	"magento_external_public_list_categories":      "categoryList",
	"magento_external_public_create_cart":          "cart_id",
	"magento_external_public_add_to_cart":          "cart_id, cart_created, cart, user_errors",
	"magento_external_public_get_cart":             "cart_id, cart, card",
	"magento_external_public_update_cart_item":     "cart_id, cart, card",
	"magento_external_public_remove_cart_item":     "cart_id, cart, card",
	"magento_external_public_get_store_stock":      "card, stores_in_stock, stores_out_of_stock, checked_variants",
	"magento_external_public_compare_products":     "card, highlights, not_found, total",
	"magento_external_public_suggest_by_budget":    "card, items, totals",
	"magento_external_public_lookup_order":         "verified, order, card, order_access_token, token_expires_at",
	"magento_external_public_update_delivery":      "changes, message, card",
	"magento_external_public_get_exchange_options": "eligible, card",
	"magento_external_public_create_exchange":      "request, card",
	"magento_external_public_get_exchange_status":  "count, cards",
	"magento_external_public_my_orders":            "total_count, orders, card",
	"magento_external_public_my_order_detail":      "order, card, order_access_token, token_expires_at",
	"magento_external_public_get_ticket_options":   "card, existing_tickets",
	"magento_external_public_create_ticket":        "ticket, card, photos_required",
	"magento_external_public_get_ticket_status":    "count, cards",
	// Orders
	"magento_external_list_orders":          "items, total_count",
	"magento_external_get_order":            "entity_id, increment_id, status, grand_total, items",
	"magento_external_add_order_comment":    "",
	"magento_external_cancel_order":         "",
	"magento_external_hold_order":           "",
	"magento_external_verify_and_get_order": "verified, order_number, status, status_label, total_amount, shipping, items",
	// Customers
	"magento_external_list_customers":  "items, total_count",
	"magento_external_get_customer":    "id, email, firstname, lastname, addresses, group_id",
	"magento_external_create_customer": "id, email, firstname, lastname, group_id",
	"magento_external_update_customer": "id, email, firstname, lastname",
	// Inventory
	"magento_external_get_stock_item":         "item_id, product_id, qty, is_in_stock, manage_stock",
	"magento_external_update_stock_item":      "item_id",
	"magento_external_list_inventory_sources": "items, total_count",
	"magento_external_get_source_items":       "items, total_count",
	// Categories
	"magento_external_list_categories":         "id, name, is_active, position, children_data",
	"magento_external_get_category":            "id, parent_id, name, is_active, position, level, custom_attributes",
	"magento_external_list_category_products":  "sku, position, category_id",
	"magento_external_assign_category_product": "",
	// Invoices & Shipments
	"magento_external_list_invoices":   "items, total_count",
	"magento_external_get_invoice":     "entity_id, order_id, grand_total, state",
	"magento_external_create_shipment": "",
	// Store
	"magento_external_list_store_views":   "id, code, name, website_id, is_active",
	"magento_external_list_store_configs": "id, code, website_id, locale, base_currency_code, timezone",
	// Promotions
	"magento_external_list_sales_rules":  "items, total_count",
	"magento_external_get_sales_rule":    "rule_id, name, is_active, discount_amount",
	"magento_external_delete_coupon":     "result",
	"magento_external_create_sales_rule": "rule_id, name, is_active, coupon_type, simple_action, discount_amount",
	"magento_external_update_sales_rule": "rule_id, name, is_active, coupon_type, simple_action, discount_amount",
	"magento_external_generate_coupons":  "coupon_codes, count",
	"magento_external_set_special_price": "sku, price, old_special_price, old_special_from_date, old_special_to_date, special_price, special_from_date, special_to_date, success",
	"magento_external_bulk_update_price": "total_items, updated_count, failed_count, failed_items, results, success",
	// Credit Memos
	"magento_external_list_credit_memos":  "items, total_count",
	"magento_external_get_credit_memo":    "entity_id, order_id, grand_total, items",
	"magento_external_create_credit_memo": "creditmemo_id",
	// CMS
	"magento_external_list_cms_pages":  "items, total_count",
	"magento_external_get_cms_page":    "id, identifier, title, content, is_active",
	"magento_external_list_cms_blocks": "items, total_count",
	"magento_external_get_cms_block":   "id, identifier, title, content, is_active",
	// Product Media
	"magento_external_list_product_media": "id, media_type, label, file, url, file_path, types",
	"magento_external_get_product_media":  "id, media_type, file, url, file_path, position",
	// Cart
	"magento_external_create_empty_cart": "cart_id",
	"magento_external_get_cart":          "id, items, grand_total",
	"magento_external_add_cart_item":     "item_id, sku, qty, price",
}

// successTools return a `success` flag in their result; the others return raw
// Magento JSON or a domain object without it.
var successTools = map[string]bool{
	"magento_external_get_product_import_template": true,
	"magento_external_import_create_products":      true,
	"magento_external_import_update_products":      true,
	"magento_external_public_update_delivery":      true,
	"magento_external_public_get_exchange_options": true,
	"magento_external_public_create_exchange":      true,
	"magento_external_public_get_exchange_status":  true,
	"magento_external_public_my_orders":            true,
	"magento_external_public_get_ticket_options":   true,
	"magento_external_public_create_ticket":        true,
	"magento_external_public_get_ticket_status":    true,
}

type relatedMeta struct {
	tool  string
	field string
}

var paramRelated = map[string]relatedMeta{
	"sku":           {tool: "magento_external_list_products", field: "items[0].sku"},
	"order_id":      {tool: "magento_external_list_orders", field: "items[0].entity_id"},
	"customer_id":   {tool: "magento_external_list_customers", field: "items[0].id"},
	"category_id":   {tool: "magento_external_list_categories", field: "id"},
	"invoice_id":    {tool: "magento_external_list_invoices", field: "items[0].entity_id"},
	"creditmemo_id": {tool: "magento_external_list_credit_memos", field: "items[0].entity_id"},
	"rule_id":       {tool: "magento_external_list_sales_rules", field: "items[0].rule_id"},
	"page_id":       {tool: "magento_external_list_cms_pages", field: "items[0].id"},
	"block_id":      {tool: "magento_external_list_cms_blocks", field: "items[0].id"},
	"cart_id":       {tool: "magento_external_create_empty_cart", field: "cart_id"},
	"entry_id":      {tool: "magento_external_list_product_media", field: "[0].id"},
	"source_code":   {tool: "magento_external_list_inventory_sources", field: "items[0].source_code"},
}

// publicParamRelated points public (guest) tools at other public tools, so the
// agent never chains a guest flow into an admin tool that needs credentials.
var publicParamRelated = map[string]relatedMeta{
	"sku":         {tool: "magento_external_public_search_products", field: "products.items[0].sku"},
	"category_id": {tool: "magento_external_public_list_categories", field: "categoryList[].id"},
	"cart_id":     {tool: "magento_external_public_create_cart", field: "cart_id"},
}

const lookupOrder = "magento_external_public_lookup_order"

// toolParamRelated overrides the shared mapping for one parameter of one tool,
// where the generic producer would send the agent to the wrong value: a cart
// line needs the child SKU of the chosen color and size, not the parent SKU
// that a search returns.
var toolParamRelated = map[string]map[string]relatedMeta{
	"magento_external_public_add_to_cart": {
		"sku":     {tool: "magento_external_public_get_product", field: "products.items[0].variants[].product.sku"},
		"cart_id": {tool: "magento_external_public_add_to_cart", field: "cart_id"},
	},
	"magento_external_public_update_cart_item": {
		"sku":     {tool: "magento_external_public_get_cart", field: "card.items[].sku"},
		"cart_id": {tool: "magento_external_public_add_to_cart", field: "cart_id"},
	},
	"magento_external_public_remove_cart_item": {
		"sku":     {tool: "magento_external_public_get_cart", field: "card.items[].sku"},
		"cart_id": {tool: "magento_external_public_add_to_cart", field: "cart_id"},
	},
	"magento_external_public_get_cart": {
		"cart_id": {tool: "magento_external_public_add_to_cart", field: "cart_id"},
	},
	"magento_external_update_stock_item": {
		"item_id": {tool: "magento_external_get_stock_item", field: "item_id"},
	},
	"magento_external_list_categories": {
		"root_category_id": {tool: "magento_external_list_categories", field: "id"},
	},
	"magento_external_public_list_categories": {
		"category_id": {tool: "magento_external_public_list_categories", field: "categoryList[].id"},
	},
	"magento_external_list_store_configs": {
		"store_codes": {tool: "magento_external_list_store_views", field: "[].code"},
	},
	"magento_external_public_get_store_stock": {
		"size":  {tool: "magento_external_public_get_product", field: "products.items[0].available_sizes[]"},
		"color": {tool: "magento_external_public_get_product", field: "products.items[0].available_colors[]"},
	},
	"magento_external_public_compare_products": {
		"skus": {tool: "magento_external_public_search_products", field: "products.items[].sku"},
	},
	"magento_external_bulk_update_price": {
		"skus": {tool: "magento_external_list_products", field: "items[].sku"},
	},
	"magento_external_create_sales_rule": {
		"condition_sku_list": {tool: "magento_external_list_products", field: "items[].sku"},
	},
	"magento_external_update_sales_rule": {
		"condition_sku_list": {tool: "magento_external_list_products", field: "items[].sku"},
	},
	"magento_external_public_update_delivery": {
		"order_access_token": {tool: lookupOrder, field: "order_access_token"},
	},
	"magento_external_public_get_exchange_options": {
		"order_access_token": {tool: lookupOrder, field: "order_access_token"},
		"item":               {tool: lookupOrder, field: "order.items[].sku"},
	},
	"magento_external_public_create_exchange": {
		"order_access_token": {tool: lookupOrder, field: "order_access_token"},
		"item":               {tool: "magento_external_public_get_exchange_options", field: "items[].sku"},
		"new_size":           {tool: "magento_external_public_get_exchange_options", field: "card.sizes"},
		"method":             {tool: "magento_external_public_get_exchange_options", field: "card.methods[].value"},
	},
	"magento_external_public_get_exchange_status": {
		"order_access_token": {tool: lookupOrder, field: "order_access_token"},
	},
	"magento_external_public_my_order_detail": {
		"order_number": {tool: "magento_external_public_my_orders", field: "orders[].order_number"},
	},
	"magento_external_public_get_ticket_options": {
		"order_access_token": {tool: lookupOrder, field: "order_access_token"},
	},
	"magento_external_public_create_ticket": {
		"order_access_token": {tool: lookupOrder, field: "order_access_token"},
		"category":           {tool: "magento_external_public_get_ticket_options", field: "card.categories[].value"},
		"item":               {tool: "magento_external_public_get_ticket_options", field: "card.items[].sku"},
		"qty":                {tool: "magento_external_public_get_ticket_options", field: "card.items[].returnable_qty"},
		"reason":             {tool: "magento_external_public_get_ticket_options", field: "card.return_reasons[].value"},
		"new_size":           {tool: "magento_external_public_get_exchange_options", field: "card.sizes[].label"},
	},
	"magento_external_public_get_ticket_status": {
		"order_access_token": {tool: lookupOrder, field: "order_access_token"},
	},
}

func annotateRelated(toolName string, props map[string]interface{}) {
	related := paramRelated
	if strings.HasPrefix(toolName, "magento_external_public_") {
		related = publicParamRelated
	}
	overrides := toolParamRelated[toolName]
	for k, v := range props {
		propMap, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		if k == "sku" && toolName == "magento_external_create_product" {
			continue
		}
		rel, hasOverride := overrides[k]
		found := hasOverride
		if !found {
			rel, found = related[k]
		}
		if found {
			if rel.tool == toolName && !hasOverride {
				continue
			}
			propMap["x-datumbridge-related-tool"] = rel.tool
			propMap["x-datumbridge-output-field"] = rel.field
		}
	}
}

func formatToolDescription(name, desc string) string {
	res := strings.TrimSpace(desc)
	if !strings.Contains(strings.ToLower(res), "capabilities:") {
		res += "\n\nCapabilities: magento." + name
	}
	if !strings.Contains(strings.ToLower(res), "outputs:") {
		outs := toolOutputs[name]
		if outs != "" && successTools[name] {
			outs += ", success"
		}
		if outs == "" {
			outs = "success"
		}
		res += "\nOutputs: " + outs
	}
	return res
}

// Register returns the full magento-mcp tool catalogue: products, orders,
// customers, inventory, categories, invoices/shipments, and store configs.
// Full scope is the default; MAGENTO_TOOLS narrows it to an explicit allowlist if set.
func Register() ([]mcp.ToolDesc, map[string]mcp.ToolHandler) {
	cfg := LoadServerConfig()
	handlers := map[string]mcp.ToolHandler{}
	var descs []mcp.ToolDesc

	add := func(name, desc string, props map[string]interface{}, required []string, h mcp.ToolHandler) {
		if !cfg.toolEnabled(name) {
			return
		}
		annotateRelated(name, props)
		input := schema(props, required)
		input["x-datumbridge-capabilities"] = []string{"magento." + name}
		if doc := registrydocs.Markdown(name); doc != "" {
			input["x-datumbridge-docs"] = doc
		}
		descs = append(descs, mcp.ToolDesc{
			Name:        name,
			Description: formatToolDescription(name, desc),
			InputSchema: input,
		})
		handlers[name] = h
	}

	registerProductTools(add)
	registerProductImportTemplateTools(add)
	registerProductImportTools(add)
	registerOrderTools(add)
	registerCustomerTools(add)
	registerInventoryTools(add)
	registerCategoryTools(add)
	registerInvoiceShipmentTools(add)
	registerStoreTools(add)
	registerPromotionTools(add)
	registerCreditMemoTools(add)
	registerCmsTools(add)
	registerProductMediaTools(add)
	registerCartTools(add)
	registerPublicCatalogTools(add)
	registerPublicShoppingTools(add)
	registerPublicOrderTools(add)
	registerPublicExchangeTools(add)
	registerPublicCustomerTools(add)
	registerPublicTicketTools(add)

	return descs, handlers
}
