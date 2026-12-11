# magento_external_public_update_delivery

Change the delivery address and/or add a delivery note for an order the shopper already verified. Calls `POST {store}/weaver/order/updateDelivery` (module `DatumBridge_Chatbot`). No store token is used: the `order_access_token` from `magento_external_public_lookup_order` proves the shopper owns the order.

## Audience

The MCP server decides this row. Weaver reads it on Setup and does not let an admin change it.

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Verify the order first with `magento_external_public_lookup_order` and reuse its `order_access_token`.
- The address and the note can change only while the order is pending, unpaid and not packed (`can_change_address` from the lookup). Otherwise explain `change_address_reason`.
- Read the full new address back and get a yes before calling, unless the shopper sent it from the chat form ("Đơn #...: tôi muốn đổi địa chỉ giao hàng sang: ...").
- To cancel an order, create a ticket with category `cancel` (`magento_external_public_create_ticket`); do not use this tool.
- On success, copy `card` verbatim inside a ```` ```order_status ```` block.
- On `token_invalid`, run the lookup again with the details the shopper already gave, then retry.

## When to call

"Đổi địa chỉ giao hàng đơn #123 sang 456 Lê Lợi, Quận 1, TP.HCM", "Nhắn shipper gọi trước khi giao".

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `order_access_token` | yes | string | `"dbo1...."` | `magento_external_public_lookup_order` → `order_access_token` | Pass the `order_access_token` string returned by the lookup for THIS order, exactly as returned (starts with `dbo1.`). Never show it to the shopper, never invent one. If it is missing or expired, run the lookup again. |
| `street` | no | string | `"456 Lê Lợi, P. Bến Nghé"` | — | New house number, street and ward in one string. Omit to only add a note. Send together with `district` and `province`. |
| `district` | with `street` | string | `"Quận 1"` | — | New district (quận/huyện). Required whenever `street` is sent. |
| `province` | with `street` | string | `"TP.HCM"` | — | New province or city (tỉnh/thành phố). Required whenever `street` is sent. |
| `note` | no | string | `"Giao giờ hành chính"` | — | Delivery note for the shipper, at most 500 characters. |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `success` | true | Present and `true` only when the store accepted the request. A refusal carries no `success`: it returns `accepted: false` with `error_code` and `message`. |
| `changes` | ["address","note"] | What was updated |
| `message` | "Đã cập nhật địa chỉ giao hàng." | Text for the shopper |
| `card` | {...} | Updated ```` ```order_status ```` card with a `notice` |

## Error codes

| `error_code` | Meaning |
|---|---|
| `token_invalid` | Token forged or expired (~30 min): look the order up again (a missing token is a tool error, see below) |
| `not_allowed` | Order already packed/shipped/canceled; `message` says why |
| `invalid_input` | Address incomplete (needs street, district, province) or nothing to change |
| `rate_limited` | Address already changed 3 times today for this order |

The `error_code` values above come back inside a normal result (`accepted: false`, or `verified: false` for lookup). That is the store's answer, not a tool failure and not a wrong argument: do not retry or change the arguments, tell the shopper `message`. Everything else is a tool error (`isError: true`, plain text, no `error_code`): `order_access_token is required: verify the order with magento_external_public_lookup_order first`; `store_url is required (connect the store under Account → Integrations, or configure MAGENTO_BASE_URL)`; `order support is not available on this store: install and enable the DatumBridge_Chatbot module ...`. Do not retry a message that asks for a missing argument: get the value first.

## Cases

1. Order not packed: the shopper submits the form → address updated, the card shows the new address and a notice.
2. Order shipped: `not_allowed` → explain; offer to add a note instead.
3. Token expired: call the lookup again, then retry.
