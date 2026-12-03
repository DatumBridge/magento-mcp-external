# magento_external_public_create_exchange

Size exchange, step 2. Creates an exchange request (`#EX000123`) for a verified order line, stored in the Magento table `datumbridge_exchange_request`, and logs it on the order for staff. Calls `POST {store}/weaver/exchange/create` (module `DatumBridge_Chatbot`).

## Audience

The MCP server decides this row. Weaver reads it on Setup and does not let an admin change it.

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Call `magento_external_public_get_exchange_options` first, so the shopper picks from real sizes and methods.
- Pass `confirm_unused: true` only after the shopper confirmed the item is unused with tags on.
- Copy `card` verbatim inside a ```` ```exchange_request ```` block and give the request number.
- Each order line can be exchanged once. Staff move the request through Đang kiểm tra → Chờ nhận hàng → Đổi size thành công in Magento admin (Sales → AI Size Exchanges).

## When to call

The shopper picked the new size and method: "Đổi sang size L, đổi khi nhận hàng giúp tôi".

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `order_access_token` | yes | string | `"dbo1...."` | `magento_external_public_lookup_order` → `order_access_token` | Pass the `order_access_token` string returned by the lookup for THIS order, exactly as returned (starts with `dbo1.`). Never show it to the shopper, never invent one. If it is missing or expired, run the lookup again. |
| `item` | no | string | `"BLZ-M-BE"` | `magento_external_public_get_exchange_options` → `items[].sku` | SKU, order item ID or part of the name of the product to exchange. Omit for single-product orders; otherwise use the same value used in the options call. |
| `new_size` | yes | string | `"L"` | `magento_external_public_get_exchange_options` → `card.sizes[].label` | Size label exactly as the options list it (`"L"`), only one with `in_stock: true` and `current: false`. |
| `method` | yes | string | `"at_delivery"` | `magento_external_public_get_exchange_options` → `card.methods[].value` | Exactly `"at_delivery"` (exchange when the parcel arrives, only before delivery) or `"return_ship"` (send the item back), and only a value whose `available` is true. |
| `confirm_unused` | yes | boolean | `true` | — | JSON boolean `true`, sent only after the shopper said the item is unused with tags on. Never send `true` on your own. |
| `note` | no | string | `"Áo hơi rộng"` | — | Shopper's own words about the reason. Omit when none. |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `success` | true | `false` when the call failed or the item cannot be handled; then read `message` and `error_code`. |
| `request.request_number` | "EX000123" | Request number for the shopper |
| `request.timeline` | [{"key":"created","status":"current"}] | Progress steps |
| `card` | {...} | ```` ```exchange_request ```` card |

## Error codes

| `error_code` | Meaning |
|---|---|
| `confirmation_required` | Ask the shopper to confirm the item is unused with tags on |
| `not_allowed` | Condition failed (window, discounted, already exchanged), size out of stock or method unavailable |
| `invalid_input` | Unknown size, same size, or several products without `item` |
| `token_invalid` | Look the order up again |

The `error_code` values above come back inside a normal result (`success: false`, or `verified: false` for lookup), so read `message`. Everything else is a tool error (`isError: true`, plain text, no `error_code`): `order_access_token is required: verify the order with magento_external_public_lookup_order first`; `new_size and method (at_delivery or return_ship) are required`; `store_url is required (connect the store under Account → Integrations, or configure MAGENTO_BASE_URL)`; `order support is not available on this store: install and enable the DatumBridge_Chatbot module ...`. Do not retry a message that asks for a missing argument: get the value first.

## Cases

1. M → L, at delivery, before shipping → `EX000123` created with status "Đã tạo yêu cầu".
2. Second request for the same line → `not_allowed` ("Sản phẩm đã có yêu cầu đổi #EX...").
3. Size L out of stock → `not_allowed`; suggest the sizes still in stock.
