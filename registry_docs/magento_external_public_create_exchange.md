# magento_external_public_create_exchange

Size exchange before packing, step 2. Only for orders that are pending, unpaid and not packed yet (lookup `is_editable`). After delivery use `magento_external_public_create_ticket` with category `exchange`. Creates an exchange request (`#EX000123`) for a verified order line, stored in the Magento table `datumbridge_exchange_request`, and logs it on the order for staff. Calls `POST {store}/weaver/exchange/create` (module `DatumBridge_Chatbot`).

## Audience

The MCP server decides this row. Weaver reads it on Setup and does not let an admin change it.

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Call `magento_external_public_get_exchange_options` first, so the shopper picks from real sizes. Then stop and wait: call this tool only in a later turn, after the shopper has chosen one size. Never call both tools in the same turn, and never fill `new_size` yourself.
- Only for orders that are pending, unpaid and not packed. A paid order can only be canceled (ticket category `cancel`).
- Copy `card` verbatim inside a ```` ```exchange_request ```` block and give the request number.
- Each order line can be exchanged once. Staff move the request through Đang kiểm tra → Đổi size thành công in Magento admin (Sales → AI Size Exchanges).

## When to call

The shopper picked the new size and method: "Đổi sang size L giúp tôi" (đơn chưa đóng gói).

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `order_access_token` | yes | string | `"dbo1...."` | `magento_external_public_lookup_order` → `order_access_token` | Pass the `order_access_token` string returned by the lookup for THIS order, exactly as returned (starts with `dbo1.`). Never show it to the shopper, never invent one. If it is missing or expired, run the lookup again. |
| `item` | no | string | `"BLZ-M-BE"` | `magento_external_public_get_exchange_options` → `items[].sku` | The full SKU of the product to exchange, copied from `items[].sku` of the options result (e.g. `"M-TEE-016-Trang-M"`). Omit only for single-product orders. |
| `new_size` | yes | string | `"L"` | `magento_external_public_get_exchange_options` → `card.sizes` | ONE size label the shopper picked from `card.sizes` (never the whole list), copied as the options show it (`"L"`), with `in_stock: true` and `current: false`. A short plain string: never an expression, a `{{...}}` placeholder, a field path such as `card.sizes[].label`, or a list of sizes. Do not fill it until the shopper has named a size. |
| `method` | no | string | `"before_packing"` | `magento_external_public_get_exchange_options` → `card.methods[].value` | Only `"before_packing"` (the warehouse packs the new size instead of the old one). Omit it; the module always stores `before_packing`. |
| `note` | no | string | `"Áo hơi rộng"` | — | Shopper's own words about the reason. Omit when none. |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `success` | true | Present and `true` only when the store accepted the request. A refusal carries no `success`: it returns `accepted: false` with `error_code` and `message`. |
| `request.request_number` | "EX000123" | Request number for the shopper |
| `request.timeline` | [{"key":"created","status":"current"}] | Progress steps |
| `card` | {...} | ```` ```exchange_request ```` card |

## Error codes

| `error_code` | Meaning |
|---|---|
| `not_allowed` | Order not pending, paid or already packed, discounted item, already exchanged, or size out of stock |
| `invalid_input` | Unknown size, same size, or several products without `item` |
| `token_invalid` | Look the order up again |

The `error_code` values above come back inside a normal result (`accepted: false`, or `verified: false` for lookup). That is the store's answer, not a tool failure and not a wrong argument: do not retry or change the arguments, tell the shopper `message`. Everything else is a tool error (`isError: true`, plain text, no `error_code`): `order_access_token is required: verify the order with magento_external_public_lookup_order first`; `new_size is required`; `store_url is required (connect the store under Account → Integrations, or configure MAGENTO_BASE_URL)`; `order support is not available on this store: install and enable the DatumBridge_Chatbot module ...`. Do not retry a message that asks for a missing argument: get the value first.

## Cases

1. M → L, order pending and not packed → `EX000123` created with status "Đã tạo yêu cầu".
2. Second request for the same line → `not_allowed` ("Sản phẩm đã có yêu cầu đổi #EX...").
3. Size L out of stock → `not_allowed`; suggest the sizes still in stock.
