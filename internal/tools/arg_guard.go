package tools

import (
	"fmt"
	"strings"

	"github.com/datumbridge/magento-mcp/internal/mcp"
)

// orderArgKeys are the order-support arguments a planner may fill with an unresolved
// reference such as "{{lookup-order-1.order_access_token}}" or "${token}".
var orderArgKeys = []string{
	"order_access_token", "item", "sku", "new_size", "method", "category", "reason",
	"description", "note", "street", "district", "province",
}

// isPlaceholderValue reports whether s is a template reference instead of a real value.
func isPlaceholderValue(s string) bool {
	return strings.Contains(s, "{{") || strings.Contains(s, "}}") || strings.Contains(s, "${")
}

// rejectPlaceholderArgs refuses a call whose order-support arguments hold an unresolved
// reference, so nothing is sent to the store with a made-up value.
func rejectPlaceholderArgs(m map[string]interface{}) map[string]interface{} {
	for _, key := range orderArgKeys {
		v := strArg(m, key)
		if v == "" || !isPlaceholderValue(v) {
			continue
		}
		if key == "order_access_token" {
			return mcp.ToolResultError(fmt.Sprintf("order_access_token %q is a placeholder, not a token: call magento_external_public_lookup_order for this order (in its own step), then retry with the exact `order_access_token` string of its result (it starts with \"dbo1.\")", v))
		}
		return mcp.ToolResultError(fmt.Sprintf("%s %q is a placeholder, not a real value: use the exact value from the previous tool result or the shopper's message, never a {{...}} or ${...} reference", key, v))
	}
	return nil
}
