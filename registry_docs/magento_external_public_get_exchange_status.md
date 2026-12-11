# magento_external_public_get_exchange_status

List the size exchange requests of a verified order with their progress. Calls `POST {store}/weaver/exchange/status` (module `DatumBridge_Chatbot`).

## Audience

The MCP server decides this row. Weaver reads it on Setup and does not let an admin change it.

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Verify the order first with `magento_external_public_lookup_order`; its `order.exchanges` already lists the requests, so call this tool only to refresh them.
- Copy the relevant `cards` entry verbatim inside a ```` ```exchange_request ```` block.
- If `count` is 0, tell the shopper the order has no exchange request yet.

## When to call

"Yêu cầu đổi size của tôi tới đâu rồi?", "Kiểm tra yêu cầu EX000123".

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `order_access_token` | yes | string | `"dbo1...."` | `magento_external_public_lookup_order` → `order_access_token` | Pass the `order_access_token` string returned by the lookup for THIS order, exactly as returned (starts with `dbo1.`). Never show it to the shopper, never invent one. If it is missing or expired, run the lookup again. |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `success` | true | Present and `true` only when the store accepted the request. A refusal carries no `success`: it returns `accepted: false` with `error_code` and `message`. |
| `count` | 1 | Number of requests |
| `cards` | [{"request_number":"EX000123","status_label":"Đang kiểm tra","timeline":[...]}] | One ```` ```exchange_request ```` card per request, newest first |

## Error codes

| `error_code` | Meaning |
|---|---|
| `token_invalid` | Look the order up again |

The `error_code` values above come back inside a normal result (`accepted: false`, or `verified: false` for lookup). That is the store's answer, not a tool failure and not a wrong argument: do not retry or change the arguments, tell the shopper `message`. Everything else is a tool error (`isError: true`, plain text, no `error_code`): `order_access_token is required: verify the order with magento_external_public_lookup_order first`; `store_url is required (connect the store under Account → Integrations, or configure MAGENTO_BASE_URL)`; `order support is not available on this store: install and enable the DatumBridge_Chatbot module ...`. Do not retry a message that asks for a missing argument: get the value first.

## Cases

1. A request in review → card with "Đang kiểm tra" as the current step.
2. No request → `count: 0`.
