# magento_external_public_my_order_detail

Details of one order belonging to the logged-in shopper, without asking for phone or email. Same result as `magento_external_public_lookup_order`, including `order_access_token` for follow-up actions. Calls `POST {store}/weaver/customer/order` (module `DatumBridge_Chatbot`).

## Audience

The MCP server decides this row. Weaver reads it on Setup and does not let an admin change it.

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Use only when the conversation has a `customer_access_token` context line. Copy the token exactly.
- Copy `card` verbatim inside a ```` ```order_status ```` block.
- Keep `order_access_token` for `magento_external_public_update_delivery` and the exchange tools; never show it.
- An order of another customer answers `not_found`, the same as a missing one.

## When to call

A logged-in shopper picks an order from the list or names one: "Xem đơn 000000123", "Đơn mới nhất của tôi đang ở đâu?".

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `customer_access_token` | yes | string | `"dbc1...."` | — | The signed token from the conversation context line "[Khách đã đăng nhập … customer_access_token: …]" (starts with `dbc1.`), copied exactly. |
| `order_number` | yes | string | `"000000123"` | `magento_external_public_my_orders` → `orders[].order_number` | Order number as the shopper said it, or copied from the order list. |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `order` | {...} | Status, items, timeline, ETA, address, exchanges |
| `card` | {...} | ```` ```order_status ```` card |
| `order_access_token` | "dbo1...." | For delivery changes and size exchange |
| `token_expires_at` | "2026-10-16T10:30:00+00:00" | When `order_access_token` stops working |

## Error codes

| `error_code` | Meaning |
|---|---|
| `token_invalid` | Token forged, expired or revoked by logout (a missing token is a tool error, see below) |
| `not_found` | No such order in this account |
| `invalid_input` | No order number |

The `error_code` values above come back inside a normal result (`accepted: false`, or `verified: false` for lookup). That is the store's answer, not a tool failure and not a wrong argument: do not retry or change the arguments, tell the shopper `message`. Everything else is a tool error (`isError: true`, plain text, no `error_code`): `customer_access_token is required; the shopper is not logged in, use magento_external_public_lookup_order instead`; `order_number is required; call magento_external_public_my_orders to list the shopper's orders`; `store_url is required (connect the store under Account → Integrations, or configure MAGENTO_BASE_URL)`; `order support is not available on this store: install and enable the DatumBridge_Chatbot module ...`. Do not retry a message that asks for a missing argument: get the value first.

## Cases

1. "Đơn mới nhất của tôi đâu?" → `magento_external_public_my_orders` → this tool with the first order number.
2. Shopper asks for an order of another account → `not_found`.
