# magento_external_public_create_ticket

Support request, step 2: a complaint, a return (`return`), an exchange after delivery (`exchange`) or a cancellation request (`cancel`). Creates a support ticket (`#TK000123`) stored in the Magento table `datumbridge_support_ticket` and adds a staff-only note to the order. The returned card includes a per-ticket upload URL and token, so the chatbox can send up to 5 photos (JPG/PNG/WEBP, 5MB each) straight to Magento. Photos are kept in `var/datumbridge/tickets` and are visible only to staff, in **Sales → AI Support Tickets**. Calls `POST {store}/weaver/ticket/create`.

## Audience

The MCP server decides this row. Weaver reads it on Setup and does not let an admin change it.

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Verify the order first and reuse its `order_access_token`.
- `defective`, `missing_item` and `wrong_item` need the product: pass `item` when the order has several products.
- `return`: only after delivery; needs `item`, `qty` and `reason` (code from `get_ticket_options` `card.return_reasons`). The result has `photos_required: true` until the shopper uploads at least one photo: ask for photos with the card.
- `exchange`: only after delivery; needs `item`, `qty` and `new_size`. Use it, not `create_exchange`, once the shopper received the goods.
- `cancel`: only when the order has not shipped; one open cancel ticket per order. Staff cancel and refund.
- Copy `card` verbatim inside a ```` ```support_ticket ```` block. Never retype or shorten `card.upload`.
- Tell the shopper the ticket number and invite them to add photos with the card's upload button.
- Approval, cancellation and refunds are decided by staff; do not promise them.

## When to call

The shopper chose the category and described the problem (from the ```` ```ticket_options ```` form or in chat).

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `order_access_token` | yes | string | `"dbo1...."` | `magento_external_public_lookup_order` → `order_access_token` | Pass the `order_access_token` string returned by the lookup for THIS order, exactly as returned (starts with `dbo1.`). Never show it to the shopper, never invent one. If it is missing or expired, run the lookup again. |
| `category` | yes | string | `"defective"` | `magento_external_public_get_ticket_options` → `card.categories[].value` | Exactly one of `"defective"`, `"missing_item"`, `"late_delivery"`, `"wrong_item"`, `"refund"`, `"other"`, `"return"`, `"exchange"`, `"cancel"` (lowercase, underscores). Map the shopper's words: lỗi/hư → `defective`, thiếu hàng → `missing_item`, giao chậm → `late_delivery`, sai sản phẩm → `wrong_item`, hoàn tiền → `refund`, trả hàng → `return`, đổi hàng sau khi nhận → `exchange`, hủy đơn → `cancel`. Only a category whose `available` is true. |
| `item` | no | string | `"BLZ-M-BE"` | `magento_external_public_get_ticket_options` → `card.items[].sku` | SKU, order item ID or part of the product name. Needed for those three categories when the order has several products; ask the shopper which one. |
| `qty` | no | integer | `1` | `magento_external_public_get_ticket_options` → `card.items[].returnable_qty` | For `return` and `exchange`: 1 to `returnable_qty`. Default 1. |
| `reason` | no | string | `"wrong_size"` | `magento_external_public_get_ticket_options` → `card.return_reasons[].value` | One of `wrong_size`, `not_as_described`, `defective`, `wrong_item`, `quality`, `changed_mind`, `other`. Optional for `exchange`. |
| `new_size` | no | string | `"L"` | `magento_external_public_get_exchange_options` → `card.sizes[].label` | Size the shopper wants. |
| `description` | no | string | `"Áo bị bung chỉ ở tay trái"` | — | The problem in the shopper's own words, at least 5 characters. Not needed for `return`, `exchange`, `cancel` (the module fills it in). |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `success` | true | Present and `true` only when the store accepted the request. A refusal carries no `success`: it returns `accepted: false` with `error_code` and `message`. |
| `ticket.ticket_number` | "TK000123" | Ticket number for the shopper |
| `ticket.timeline` | [{"key":"received","status":"current"}] | Progress |
| `photos_required` | true | `true` for `return` until the shopper sends at least 1 photo |
| `card.upload` | {"url":"https://store/weaver/ticket/upload","token":"dbu1…","remaining":5} | Photo upload for the chatbox |

## Error codes

| `error_code` | Meaning |
|---|---|
| `invalid_input` | Unknown category, description too short, product, reason, new size or quantity missing or invalid |
| `not_allowed` | The order does not allow it (return/exchange before delivery, cancel after shipping, open cancel ticket exists, items already returned) |
| `rate_limited` | Too many tickets today for this order |
| `token_invalid` | Look the order up again |

The `error_code` values above come back inside a normal result (`accepted: false`, or `verified: false` for lookup). That is the store's answer, not a tool failure and not a wrong argument: do not retry or change the arguments, tell the shopper `message`. Everything else is a tool error (`isError: true`, plain text, no `error_code`): `order_access_token is required: verify the order with magento_external_public_lookup_order (or magento_external_public_my_order_detail) first`; `category is required`; `store_url is required (connect the store under Account → Integrations, or configure MAGENTO_BASE_URL)`; `order support is not available on this store: install and enable the DatumBridge_Chatbot module ...`. Do not retry a message that asks for a missing argument: get the value first.

## Cases

1. Defective blazer → `TK000123` created → the shopper uploads 2 photos from the card.
2. Late delivery → no product needed → ticket created.
3. Delivered order, wrong size → `category: return`, `reason: wrong_size` → ticket created, `photos_required: true` → the shopper uploads photos.
4. Delivered order, wants size L → `category: exchange`, `new_size: L` → ticket created.
5. Order not shipped → `category: cancel` → ticket created; staff cancel and refund.
