package registrydocs

import (
	"strings"
	"testing"
)

var allTools = []string{
	// Products (9)
	"magento_external_list_products",
	"magento_external_get_product",
	"magento_external_create_product",
	"magento_external_update_product",
	"magento_external_delete_product",
	"magento_external_list_product_types",
	"magento_external_get_product_import_template",
	"magento_external_import_create_products",
	"magento_external_import_update_products",
	// Orders (5)
	"magento_external_list_orders",
	"magento_external_get_order",
	"magento_external_add_order_comment",
	"magento_external_cancel_order",
	"magento_external_hold_order",
	// Customers (4)
	"magento_external_list_customers",
	"magento_external_get_customer",
	"magento_external_create_customer",
	"magento_external_update_customer",
	// Inventory (4)
	"magento_external_get_stock_item",
	"magento_external_update_stock_item",
	"magento_external_list_inventory_sources",
	"magento_external_get_source_items",
	// Categories (4)
	"magento_external_list_categories",
	"magento_external_get_category",
	"magento_external_list_category_products",
	"magento_external_assign_category_product",
	// Invoices & Shipments (3)
	"magento_external_list_invoices",
	"magento_external_get_invoice",
	"magento_external_create_shipment",
	// Store (2)
	"magento_external_list_store_views",
	"magento_external_list_store_configs",
	// Promotions & Sales Rules (3)
	"magento_external_list_sales_rules",
	"magento_external_get_sales_rule",
	"magento_external_delete_coupon",
	// Credit Memos / Refunds (3)
	"magento_external_list_credit_memos",
	"magento_external_get_credit_memo",
	"magento_external_create_credit_memo",
	// CMS Pages & Blocks (4)
	"magento_external_list_cms_pages",
	"magento_external_get_cms_page",
	"magento_external_list_cms_blocks",
	"magento_external_get_cms_block",
	// Product Media (2)
	"magento_external_list_product_media",
	"magento_external_get_product_media",
	// Cart / Quotes (3)
	"magento_external_create_empty_cart",
	"magento_external_get_cart",
	"magento_external_add_cart_item",
	// Public order support (5)
	"magento_external_public_lookup_order",
	"magento_external_public_update_delivery",
	"magento_external_public_get_exchange_options",
	"magento_external_public_create_exchange",
	"magento_external_public_get_exchange_status",
	// Logged-in customer (2)
	"magento_external_public_my_orders",
	"magento_external_public_my_order_detail",
	// Public shopping (3)
	"magento_external_public_get_store_stock",
	"magento_external_public_compare_products",
	"magento_external_public_suggest_by_budget",
	"magento_external_public_update_cart_item",
	"magento_external_public_remove_cart_item",
	// Complaints (3)
	"magento_external_public_get_ticket_options",
	"magento_external_public_create_ticket",
	"magento_external_public_get_ticket_status",
}

func TestMarkdown_AllToolsExist(t *testing.T) {
	for _, name := range allTools {
		doc := Markdown(name)
		if strings.TrimSpace(doc) == "" {
			t.Errorf("missing or empty embedded markdown for tool %q", name)
		}
		if !strings.HasPrefix(doc, "# "+name) {
			t.Errorf("doc for %q must start with '# %s'", name, name)
		}
		for _, section := range []string{"## Audience", "## Agent rules", "## Parameters", "## Success fields", "## Error codes", "## Cases"} {
			if !strings.Contains(doc, section) {
				t.Errorf("doc for %q missing section %q", name, section)
			}
		}
		if !strings.Contains(doc, "Related tool") {
			t.Errorf("doc for %q missing 'Related tool' in Parameters table", name)
		}
		if len(doc) > 24000 {
			t.Errorf("doc for %q exceeds max 24000 chars: %d", name, len(doc))
		}
	}
}

func TestMarkdown_AudienceSection(t *testing.T) {
	for _, name := range allTools {
		doc := Markdown(name)
		if !strings.Contains(doc, "## Audience") {
			t.Fatalf("tool %q missing ## Audience", name)
		}
		part := strings.Split(doc, "## Audience")[1]
		part = strings.Split(part, "\n## ")[0]

		lines := strings.Split(part, "\n")
		var rows []string
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "|") && !strings.HasPrefix(trimmed, "|--") && !strings.Contains(trimmed, "Who") {
				rows = append(rows, trimmed)
			}
		}
		if len(rows) != 1 {
			t.Fatalf("tool %q: expected 1 Audience row, got %d", name, len(rows))
		}
		cols := strings.Split(rows[0], "|")
		if len(cols) < 3 {
			t.Fatalf("tool %q: invalid Audience row: %q", name, rows[0])
		}
		who := strings.TrimSpace(cols[1])
		token := strings.TrimSpace(cols[2])

		switch who {
		case "anonymous", "external", "internal":
		default:
			t.Errorf("tool %q: invalid Audience Who: %q", name, who)
		}

		switch token {
		case "required", "none":
		default:
			t.Errorf("tool %q: invalid Audience Token: %q", name, token)
		}

		if who == "anonymous" && token != "none" {
			t.Errorf("tool %q: anonymous audience must use token 'none', got %q", name, token)
		}
		if who != "anonymous" && token != "required" {
			t.Errorf("tool %q: %s audience must use token 'required', got %q", name, who, token)
		}
	}
}

func TestMarkdown_SecurityAndErrors(t *testing.T) {
	if Markdown("non_existent_tool_xyz") != "" {
		t.Fatal("missing tool must return empty string")
	}
	if Markdown("../cmd/api/main") != "" {
		t.Fatal("path traversal with .. must return empty string")
	}
	if Markdown("subdir/tool") != "" {
		t.Fatal("path traversal with / must return empty string")
	}
}

// Every embedded guide, not only the ones in allTools, must give the agent a
// Related tool column next to the sample, so it knows where each value comes from.
func TestMarkdown_EveryParametersTableHasRelatedTool(t *testing.T) {
	entries, err := files.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".md")
		if name == e.Name() {
			continue
		}
		doc := Markdown(name)
		parts := strings.SplitN(doc, "## Parameters", 2)
		if len(parts) != 2 {
			t.Errorf("doc for %q has no ## Parameters section", name)
			continue
		}
		params := strings.SplitN(parts[1], "\n## ", 2)[0]
		checked++
		if strings.Contains(params, "no required parameters") || strings.Contains(params, "no parameters") {
			continue
		}
		if !strings.Contains(params, "| Related tool |") {
			t.Errorf("doc for %q: Parameters table needs a 'Related tool' column", name)
		}
	}
	if checked == 0 {
		t.Fatal("no embedded guides found")
	}
}

// The server has no error_code envelope and no schema validation: guides must
// not describe codes or JSON-RPC behaviour it never produces.
func TestMarkdown_ErrorSectionsMatchWhatTheServerDoes(t *testing.T) {
	entries, err := files.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	invented := []string{
		"FastMCP", "VALIDATION_ERROR", "UPSTREAM_ERROR", "CREDENTIALS_REQUIRED",
		"INVALID_CREDENTIALS", "PERMISSION_DENIED", "RATE_LIMIT", "AUTH_ERROR",
		"INTERNAL_ERROR", "PROVIDER_ERROR", "MAGENTO_ERROR", "`NOT_FOUND`",
	}
	checked := 0
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".md")
		if name == e.Name() {
			continue
		}
		doc := Markdown(name)
		checked++
		for _, h := range []string{"## Error codes", "## Cases"} {
			if !strings.Contains(doc, "\n"+h+"\n") {
				t.Errorf("doc for %q has no %q section", name, h)
			}
		}
		for _, bad := range invented {
			if strings.Contains(doc, bad) {
				t.Errorf("doc for %q mentions %q, which this server never returns", name, bad)
			}
		}
		for _, line := range strings.Split(doc, "\n") {
			if strings.Contains(line, "-32602") && !strings.Contains(line, "only when") && !strings.Contains(line, "not used") {
				t.Errorf("doc for %q claims -32602 for a case the handler answers with a tool error: %s", name, line)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no embedded guides found")
	}
}
