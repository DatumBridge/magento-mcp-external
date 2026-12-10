package tools

import (
	"encoding/json"

	"github.com/datumbridge/magento-mcp/internal/mcp"
)

const (
	ticketOptionsPath = "/weaver/ticket/options"
	ticketCreatePath  = "/weaver/ticket/create"
	ticketStatusPath  = "/weaver/ticket/status"
)

func registerPublicTicketTools(add toolAdder) {
	add(
		"magento_external_public_get_ticket_options",
		"Support request step 1, for an order the shopper verified (magento_external_public_lookup_order or magento_external_public_my_order_detail). "+
			"Returns the request categories (complaints: Sản phẩm lỗi/hư hỏng, Thiếu hàng, Giao hàng chậm, Sai sản phẩm, Hoàn tiền, Khác; plus Hoàn trả hàng, Đổi hàng sau khi nhận, Yêu cầu hủy đơn), "+
			"each with `available` / `unavailable_reason` and what the form needs (`needs_item`, `needs_qty`, `needs_reason`, `needs_size`, `photos_required`), the return reasons, the order's products (with `returnable_qty`) and existing tickets. "+
			"Only offer categories with `available: true`; for the others explain `unavailable_reason`. "+
			"Show the form by copying `card` verbatim inside a ```ticket_options ... ``` block.",
		publicProps(map[string]interface{}{
			"order_access_token": map[string]interface{}{"type": "string", "description": tokenParamDesc},
		}),
		[]string{"order_access_token"},
		handleMagentoPublicGetTicketOptions,
	)

	add(
		"magento_external_public_create_ticket",
		"Support request step 2: create a support ticket (#TK000123) for a verified order: a complaint, a return, an exchange after delivery, or an order cancellation request. "+
			"Categories defective, missing_item and wrong_item need the product (`item`). "+
			"return (hoàn trả, only after the order was delivered) needs `item`, `qty` and `reason`, and the shopper must then send photos of the product: when `photos_required` is true in the result, ask the shopper to add photos with the card. "+
			"exchange (đổi hàng sau khi nhận, only after delivery) needs `item`, `qty` and `new_size`; use it, not magento_external_public_create_exchange, when the shopper already received the goods. "+
			"cancel (yêu cầu hủy đơn) is only for orders not shipped yet; a paid order can only be canceled, not edited. Staff cancel the order and refund it. "+
			"Never promise a refund or approval: staff decide. "+
			"Show the result by copying `card` verbatim inside a ```support_ticket ... ``` block: the chatbox then lets the shopper upload up to 5 photos straight to the store. "+
			"Tell the shopper the ticket number and that staff will follow up.",
		publicProps(map[string]interface{}{
			"order_access_token": map[string]interface{}{"type": "string", "description": tokenParamDesc},
			"category": map[string]interface{}{
				"type": "string",
				"description": "REQUIRED. defective (Sản phẩm lỗi/hư hỏng), missing_item (Thiếu hàng), late_delivery (Giao hàng chậm), wrong_item (Sai sản phẩm), refund (Hoàn tiền), other (Khác), " +
					"return (hoàn trả sau khi nhận hàng: needs reason, then the shopper sends photos), exchange (đổi hàng sau khi nhận: needs new_size), cancel (yêu cầu hủy đơn, only when the order has not shipped).",
				"enum": []interface{}{"defective", "missing_item", "late_delivery", "wrong_item", "refund", "other", "return", "exchange", "cancel"},
			},
			"item":        map[string]interface{}{"type": "string", "description": "SKU, order item ID or part of the product name. Required for defective, missing_item, wrong_item, return and exchange when the order has several products."},
			"qty":         map[string]interface{}{"type": "integer", "description": "For return and exchange: how many units, from 1 to the item's `returnable_qty`. Default 1."},
			"reason":      map[string]interface{}{"type": "string", "description": "REQUIRED for return: the reason code from get_ticket_options `card.return_reasons`. Optional for exchange.", "enum": []interface{}{"wrong_size", "not_as_described", "defective", "wrong_item", "quality", "changed_mind", "other"}},
			"new_size":    map[string]interface{}{"type": "string", "description": "REQUIRED for exchange: the size the shopper wants, e.g. \"L\"."},
			"description": map[string]interface{}{"type": "string", "description": "REQUIRED for complaints (at least 5 characters): the problem in the shopper's words, e.g. \"Áo bị bung chỉ ở tay trái\". Optional for return, exchange and cancel."},
		}),
		[]string{"order_access_token", "category"},
		handleMagentoPublicCreateTicket,
	)

	add(
		"magento_external_public_get_ticket_status",
		"List the support tickets of a verified order with their progress (Đã tiếp nhận → Đang xử lý → Chờ phản hồi khách → Đã giải quyết) and number of photos. "+
			"Show the relevant one by copying its `cards` entry verbatim inside a ```support_ticket ... ``` block.",
		publicProps(map[string]interface{}{
			"order_access_token": map[string]interface{}{"type": "string", "description": tokenParamDesc},
		}),
		[]string{"order_access_token"},
		handleMagentoPublicGetTicketStatus,
	)
}

func requireOrderToken(m map[string]interface{}) (string, map[string]interface{}) {
	if bad := rejectPlaceholderArgs(m); bad != nil {
		return "", bad
	}
	token := strArg(m, "order_access_token")
	if token == "" {
		return "", mcp.ToolResultError("order_access_token is required: verify the order with magento_external_public_lookup_order (or magento_external_public_my_order_detail) first")
	}
	return token, nil
}

func handleMagentoPublicGetTicketOptions(args json.RawMessage) map[string]interface{} {
	m := argMap(args)
	token, errResult := requireOrderToken(m)
	if errResult != nil {
		return errResult
	}
	resp, errResult := callOrderEndpoint(args, ticketOptionsPath, map[string]interface{}{"order_access_token": token})
	if errResult != nil {
		return errResult
	}
	if ok, _ := resp["success"].(bool); !ok {
		return jsonResult(failureResult(resp))
	}
	card := map[string]interface{}{
		"order_number":   resp["order_number"],
		"categories":     resp["categories"],
		"return_reasons": resp["return_reasons"],
		"items":          resp["items"],
	}
	return jsonResult(map[string]interface{}{
		"success":          true,
		"existing_tickets": resp["tickets"],
		"card":             card,
	})
}

func handleMagentoPublicCreateTicket(args json.RawMessage) map[string]interface{} {
	m := argMap(args)
	token, errResult := requireOrderToken(m)
	if errResult != nil {
		return errResult
	}
	category := strArg(m, "category")
	if category == "" {
		return mcp.ToolResultError("category is required")
	}
	body := map[string]interface{}{
		"order_access_token": token,
		"category":           category,
		"item":               firstStrArg(m, "item", "sku"),
		"description":        strArg(m, "description"),
		"reason":             strArg(m, "reason"),
		"new_size":           strArg(m, "new_size"),
	}
	if v, ok := m["qty"]; ok && v != nil {
		body["qty"] = intArg(m, "qty", 1)
	}
	resp, errResult := callOrderEndpoint(args, ticketCreatePath, body)
	if errResult != nil {
		return errResult
	}
	ticket, _ := resp["ticket"].(map[string]interface{})
	if ok, _ := resp["success"].(bool); !ok || ticket == nil {
		return jsonResult(failureResult(resp))
	}

	// The card carries the per-ticket upload URL and token for the chatbox only.
	card := map[string]interface{}{}
	for k, v := range ticket {
		card[k] = v
	}
	card["upload"] = resp["upload"]
	return jsonResult(map[string]interface{}{
		"success":         true,
		"message":         resp["message"],
		"photos_required": resp["photos_required"],
		"ticket":          ticket,
		"card":            card,
	})
}

func handleMagentoPublicGetTicketStatus(args json.RawMessage) map[string]interface{} {
	m := argMap(args)
	token, errResult := requireOrderToken(m)
	if errResult != nil {
		return errResult
	}
	resp, errResult := callOrderEndpoint(args, ticketStatusPath, map[string]interface{}{"order_access_token": token})
	if errResult != nil {
		return errResult
	}
	if ok, _ := resp["success"].(bool); !ok {
		return jsonResult(failureResult(resp))
	}
	tickets, _ := resp["tickets"].([]interface{})
	return jsonResult(map[string]interface{}{
		"success":      true,
		"order_number": resp["order_number"],
		"count":        len(tickets),
		"cards":        tickets,
	})
}
