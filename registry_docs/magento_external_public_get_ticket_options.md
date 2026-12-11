# magento_external_public_get_ticket_options

Support request, step 1. For a verified order, returns the request categories (complaints, `return`, `exchange`, `cancel`) with `available` / `unavailable_reason` and what the form needs, `return_reasons`, the order's products (with `returnable_qty`) and the tickets already opened. Calls `POST {store}/weaver/ticket/options` (module `DatumBridge_Chatbot`).

## Audience

The MCP server decides this row. Weaver reads it on Setup and does not let an admin change it.

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Verify the order first (`magento_external_public_lookup_order`, or `magento_external_public_my_order_detail` for logged-in shoppers) and reuse its `order_access_token`.
- Copy `card` verbatim inside a ```` ```ticket_options ```` block. Offer only categories with `available: true`; for the others tell the shopper `unavailable_reason`. The form needs `needs_item`, `needs_qty`, `needs_reason`, `needs_size`; `photos_required` means photos are mandatory (return).
- If `existing_tickets` already has an open ticket for the same problem, show it instead of opening a new one.

## When to call

"Áo bị lỗi", "Tôi nhận thiếu hàng", "Giao sai sản phẩm", "Tôi muốn khiếu nại".

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `order_access_token` | yes | string | `"dbo1...."` | `magento_external_public_lookup_order` → `order_access_token` | Pass the `order_access_token` string returned by the lookup for THIS order, exactly as returned (starts with `dbo1.`). Never show it to the shopper, never invent one. If it is missing or expired, run the lookup again. |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `success` | true | Present and `true` only when the store accepted the request. A refusal carries no `success`: it returns `accepted: false` with `error_code` and `message`. |
| `card.categories` | [{"value":"return","label":"Hoàn trả hàng","needs_item":true,"available":false,"unavailable_reason":"Chỉ có thể hoàn trả sau khi bạn đã nhận hàng.","needs_qty":true,"needs_reason":true,"needs_size":false,"photos_required":true}] | Request types and what each needs |
| `card.return_reasons` | [{"value":"wrong_size","label":"Không vừa size"}] | Reason codes for `return` |
| `card.items` | [{"item_id":3,"name":"Áo blazer","sku":"BLZ-M-BE","size":"M","color":"Be","qty_ordered":2,"returnable_qty":1}] | Order products; `returnable_qty` 0 means it cannot be picked |
| `existing_tickets` | [{"ticket_number":"TK000001","status_label":"Đang xử lý"}] | Tickets already opened |

## Error codes

| `error_code` | Meaning |
|---|---|
| `token_invalid` | Look the order up again |

The `error_code` values above come back inside a normal result (`accepted: false`, or `verified: false` for lookup). That is the store's answer, not a tool failure and not a wrong argument: do not retry or change the arguments, tell the shopper `message`. Everything else is a tool error (`isError: true`, plain text, no `error_code`): `order_access_token is required: verify the order with magento_external_public_lookup_order (or magento_external_public_my_order_detail) first`; `store_url is required (connect the store under Account → Integrations, or configure MAGENTO_BASE_URL)`; `order support is not available on this store: install and enable the DatumBridge_Chatbot module ...`. Do not retry a message that asks for a missing argument: get the value first.

## Cases

1. "Áo bị bung chỉ" → verify the order → this tool → ```` ```ticket_options ```` form.
2. The order already has an open ticket for the same issue → show that ticket's status.
