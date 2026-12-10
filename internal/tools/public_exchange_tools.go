package tools

import (
	"encoding/json"

	"github.com/datumbridge/magento-mcp/internal/mcp"
)

// exchangeTokenParamDesc is stricter than tokenParamDesc: agents have sent {{...}} placeholders or prose here.
const exchangeTokenParamDesc = "REQUIRED. The real token string, starting with `dbo1.`, copied exactly from the result of magento_external_public_lookup_order for THIS order. " +
	"Never a {{...}} placeholder, a field path or a description. If you do not hold it yet, call magento_external_public_lookup_order first, in its own step, then use its result. If the tool says the token is invalid, look the order up again."

const (
	exchangeOptionsPath = "/weaver/exchange/options"
	exchangeCreatePath  = "/weaver/exchange/create"
	exchangeStatusPath  = "/weaver/exchange/status"
)

func registerPublicExchangeTools(add toolAdder) {
	add(
		"magento_external_public_get_exchange_options",
		"Size exchange BEFORE PACKING, step 1, for an order the shopper verified with magento_external_public_lookup_order. "+
			"Only orders that are pending, unpaid and not packed yet can change size (lookup `is_editable`); the warehouse then packs the new size instead. "+
			"If the shopper already received the goods, do not use this tool: create a ticket with magento_external_public_create_ticket, category exchange. "+
			"Returns the sizes of the same product and colour (with stock), the exchange method (before_packing, with `available` and a `note` when it is not possible) and the exchange conditions with pass/fail for this item. "+
			"This tool takes no product argument: it always returns every product of the order. An order with several products gives `card.items`, one entry per product with its own sizes, and the chatbox lets the shopper pick a size for one or more products; an order with one product gives a single card. Never ask the shopper to type which product, and never pass `item` or `sku`. "+
			"This tool only reads: show the card, then stop and let the shopper pick a size; do not create the request in the same turn. "+
			"Show the result by copying `card` verbatim inside a ```exchange_options ... ``` block.",
		publicProps(map[string]interface{}{
			"order_access_token": map[string]interface{}{"type": "string", "description": exchangeTokenParamDesc},
		}),
		[]string{"order_access_token"},
		handleMagentoPublicGetExchangeOptions,
	)

	add(
		"magento_external_public_create_exchange",
		"Size exchange BEFORE PACKING, step 2: create the exchange request after the shopper chose the new size. "+
			"Call it only in a later turn than magento_external_public_get_exchange_options, once the shopper named ONE size; never fill `new_size` yourself or in the same turn as step 1. "+
			"Only for orders that are pending, unpaid and not packed yet; a paid order can only be canceled (magento_external_public_create_ticket, category cancel). "+
			"Show the result by copying `card` verbatim inside a ```exchange_request ... ``` block, and tell the shopper the request number.",
		publicProps(map[string]interface{}{
			"order_access_token": map[string]interface{}{"type": "string", "description": exchangeTokenParamDesc},
			"item":               map[string]interface{}{"type": "string", "description": "The full SKU of the product to exchange, copied from `items[].sku` of magento_external_public_get_exchange_options (e.g. \"M-TEE-016-Trang-M\"). Omit only when the order has one product."},
			"new_size":           map[string]interface{}{"type": "string", "description": "REQUIRED. The ONE size label the shopper chose from the options, e.g. \"L\". A plain short string: not an expression, not a {{...}} placeholder, not a field path, not a list. Leave the call out until the shopper has named a size."},
			"method": map[string]interface{}{
				"type":        "string",
				"description": "Optional. Always before_packing (the warehouse packs the new size instead of the old one); omit it.",
				"enum":        []interface{}{"before_packing"},
			},
			"note": map[string]interface{}{"type": "string", "description": "Optional note from the shopper, e.g. \"Áo hơi rộng\"."},
		}),
		[]string{"order_access_token", "new_size"},
		handleMagentoPublicCreateExchange,
	)

	add(
		"magento_external_public_get_exchange_status",
		"List the size exchange requests of an order the shopper verified with magento_external_public_lookup_order, with each request's progress "+
			"(Đã tạo yêu cầu → Đang kiểm tra → Đổi size thành công; older requests may still show Chờ nhận hàng). "+
			"Show the most relevant request by copying its `cards` entry verbatim inside a ```exchange_request ... ``` block.",
		publicProps(map[string]interface{}{
			"order_access_token": map[string]interface{}{"type": "string", "description": tokenParamDesc},
		}),
		[]string{"order_access_token"},
		handleMagentoPublicGetExchangeStatus,
	)
}

func handleMagentoPublicGetExchangeOptions(args json.RawMessage) map[string]interface{} {
	m := argMap(args)
	token := strArg(m, "order_access_token")
	if token == "" {
		return mcp.ToolResultError("order_access_token is required: verify the order with magento_external_public_lookup_order first")
	}
	resp, errResult := callOrderEndpoint(args, exchangeOptionsPath, map[string]interface{}{
		"order_access_token": token,
	})
	if errResult != nil {
		return errResult
	}
	items, _ := resp["items"].([]interface{})
	if ok, _ := resp["success"].(bool); !ok || len(items) == 0 {
		return jsonResult(failureResult(resp))
	}

	if len(items) > 1 {
		cards := []interface{}{}
		for _, raw := range items {
			if it, ok := raw.(map[string]interface{}); ok {
				cards = append(cards, exchangeItemCard(it))
			}
		}
		return jsonResult(map[string]interface{}{
			"success": true,
			"items":   items,
			"card":    map[string]interface{}{"order_number": resp["order_number"], "items": cards},
		})
	}

	item, _ := items[0].(map[string]interface{})
	card := exchangeItemCard(item)
	card["order_number"] = resp["order_number"]
	return jsonResult(map[string]interface{}{
		"success":  true,
		"eligible": item["eligible"],
		"item":     item,
		"card":     card,
	})
}

// exchangeItemCard keeps the fields the chatbox shows for one product of the exchange card.
func exchangeItemCard(item map[string]interface{}) map[string]interface{} {
	card := map[string]interface{}{}
	for _, k := range []string{"item_id", "name", "sku", "color", "current_size", "price", "image_url", "sizes", "methods", "conditions", "eligible", "reason"} {
		card[k] = item[k]
	}
	return card
}

func handleMagentoPublicCreateExchange(args json.RawMessage) map[string]interface{} {
	m := argMap(args)
	token := strArg(m, "order_access_token")
	if token == "" {
		return mcp.ToolResultError("order_access_token is required: verify the order with magento_external_public_lookup_order first")
	}
	newSize := strArg(m, "new_size")
	if newSize == "" {
		return mcp.ToolResultError("new_size is required")
	}
	method := strArg(m, "method")
	if method == "" {
		method = "before_packing"
	}

	resp, errResult := callOrderEndpoint(args, exchangeCreatePath, map[string]interface{}{
		"order_access_token": token,
		"item":               firstStrArg(m, "item", "sku"),
		"new_size":           newSize,
		"method":             method,
		"note":               strArg(m, "note"),
	})
	if errResult != nil {
		return errResult
	}
	request, _ := resp["request"].(map[string]interface{})
	if ok, _ := resp["success"].(bool); !ok || request == nil {
		out := failureResult(resp)
		if conds, ok := resp["conditions"]; ok {
			out["conditions"] = conds
		}
		return jsonResult(out)
	}
	return jsonResult(map[string]interface{}{
		"success": true,
		"message": resp["message"],
		"request": request,
		"card":    request,
	})
}

func handleMagentoPublicGetExchangeStatus(args json.RawMessage) map[string]interface{} {
	m := argMap(args)
	token := strArg(m, "order_access_token")
	if token == "" {
		return mcp.ToolResultError("order_access_token is required: verify the order with magento_external_public_lookup_order first")
	}
	resp, errResult := callOrderEndpoint(args, exchangeStatusPath, map[string]interface{}{"order_access_token": token})
	if errResult != nil {
		return errResult
	}
	if ok, _ := resp["success"].(bool); !ok {
		return jsonResult(failureResult(resp))
	}
	requests, _ := resp["requests"].([]interface{})
	return jsonResult(map[string]interface{}{
		"success":      true,
		"order_number": resp["order_number"],
		"count":        len(requests),
		"cards":        requests,
	})
}
