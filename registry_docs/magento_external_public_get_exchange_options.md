# magento_external_public_get_exchange_options

Size exchange before packing, step 1. Only for orders that are pending, unpaid and not packed yet. For a verified order line, returns the sizes of the same product and colour with stock, the exchange method (`before_packing`) and the exchange conditions (`order_status`, `full_price`, `once`) evaluated for this item. Calls `POST {store}/weaver/exchange/options` (module `DatumBridge_Chatbot`).

## Audience

The MCP server decides this row. Weaver reads it on Setup and does not let an admin change it.

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Verify the order first with `magento_external_public_lookup_order` and reuse its `order_access_token`.
- Several products and no `item`: the result has `card.items[]` (one entry per product, each with its own `sizes`, `methods`, `conditions`, `eligible`). Copy `card` verbatim; the chatbox shows every product so the shopper picks sizes for one or more. Do not ask the shopper to type the product.
- Copy `card` verbatim inside a ```` ```exchange_options ```` block. Explain any condition with `status: "fail"`.
- Size exchange is only possible before packing. When the method has `available: false`, read its `note` to the shopper. If the shopper already received the goods, use `magento_external_public_create_ticket` with category `exchange` (there, `new_size` is the one label the shopper chose from `card.sizes`, not the whole list).
- This tool only reads. After showing the card, stop and ask the shopper to pick a size; creating the request (`magento_external_public_create_exchange`) is a separate later step that needs that chosen size.

## When to call

"Tôi muốn đổi size", "Áo này có size L không, đổi được không?".

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `order_access_token` | yes | string | `"dbo1...."` | `magento_external_public_lookup_order` → `order_access_token` | Pass the `order_access_token` string returned by the lookup for THIS order, exactly as returned (starts with `dbo1.`). Never show it to the shopper, never invent one. If it is missing or expired, run the lookup again. |
| `item` | no | string | `"BLZ-M-BE"` | `magento_external_public_lookup_order` → `order.items[].sku` | Which product to exchange: its SKU, the order item ID or part of its name. Omit when the order has one product. When the order has several and you omit it, `card.items[]` lists every product with its sizes. |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `success` | true | `false` when the call failed or the item cannot be handled; then read `message` and `error_code`. |
| `eligible` | true | Every checkable condition passes and other sizes exist |
| `card.sizes` | [{"label":"L","sku":"BLZ-L-BE","in_stock":true,"current":false}] | Sizes in the same colour |
| `card.methods` | [{"value":"before_packing","available":true,"note":null}] | Only before_packing; `note` holds the reason when not available |
| `card.conditions` | [{"key":"order_status","status":"pass"}] | Checklist: order_status, full_price, once; pass or fail |

## Error codes

| `error_code` | Meaning |
|---|---|
| `token_invalid` | Look the order up again |
| `not_allowed` | Order canceled |
| `not_found` | No such product in the order |

The `error_code` values above come back inside a normal result (`success: false`, or `verified: false` for lookup), so read `message`. Everything else is a tool error (`isError: true`, plain text, no `error_code`): `order_access_token is required: verify the order with magento_external_public_lookup_order first`; `store_url is required (connect the store under Account → Integrations, or configure MAGENTO_BASE_URL)`; `order support is not available on this store: install and enable the DatumBridge_Chatbot module ...`. Do not retry a message that asks for a missing argument: get the value first.

## Cases

1. One-product order → card with sizes S/M/L/XL, current size marked, out-of-stock sizes disabled.
2. Order already packed or paid → `eligible: false`, `order_status` fails.
3. Two-product order without `item` → `card.items[]` with both products → the shopper picks sizes on the form.
