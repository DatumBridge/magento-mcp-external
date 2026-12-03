# magento_external_verify_and_get_order

Verify customer ownership of an order using increment ID and email or phone number, then retrieve safe order details.

The gateway injects `credentials_json` from the connected Magento 2 account. Do not invent a token, paste a secret, or pass `credentials_path` / `credentials_json`. If those fields appear in the schema, omit them.

## Audience

The MCP server decides this row. Weaver reads it on Setup and does not let an admin change it. Anonymous still runs only through a Digital Employee. Anonymous cannot use a connected account, so its token is `none`.

| Who | Token |
|---|---|
| external | required |

## Agent rules

- Call this tool when an end user or customer asks to check the status or details of their order.
- Always require both the order number (`order_number`) and verification info (`verification`: email or phone number).
- On `isError: true` or error result, inspect `content[0].text`.
- If `verified: false`, inform the customer politely that their verification information did not match the order records.
- Scope requirement: Ensure the Magento 2 Integration ACL role has sufficient permissions (`Magento_Sales::actions_view`).

## When to call

The customer asks to check order status, delivery progress, tracking number, or items in an order by providing order number and phone or email.

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `order_number` | yes | string | "100000025" | — | Order increment ID / number displayed to customer |
| `verification` | yes | string | "0987654321" | — | Email address or phone number used when placing the order |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `verified` | true | Whether verification succeeded |
| `order_number` | "100000025" | Order increment ID |
| `status` | "processing" | Current order status code |
| `status_label` | "Đang xử lý / Chuẩn bị hàng" | Human-readable order status in Vietnamese |
| `total_amount` | 550000 | Grand total monetary charge |
| `shipping` | {"method": "Flat Rate", "recipient_name": "Nguyen *** A"} | Masked shipping info |
| `items` | [{"name": "Shirt", "sku": "SHIRT-01", "qty_ordered": 1}] | List of items ordered |

## Error codes

This server returns no `error_code` field for these failures. A failed call is an MCP tool error: `isError: true` and one plain-text message in `content[0].text`.

| Message | When | What to do |
|---|---|---|
| `order_number and verification (email or phone) are required` | `order_number` or `verification` is missing. | Ask the shopper for the missing one. Do not guess. |
| `Failed to parse Magento orders response: ...` | Magento answered with something that is not an order list. | Report the text to the user. |
| `magento HTTP 401: ...` or `magento HTTP 403: ...` | Magento rejected the credentials, or the integration role lacks the permission. | Stop. Re-connect the store, or ask the store administrator to grant the resource in Magento Admin. |
| `magento HTTP 404: ...` | The SKU, order, customer or other ID does not exist on the store. | Find a valid value with the matching list or search tool. Never invent an ID. |
| `magento HTTP 400: ...` or `magento HTTP 422: ...` | Magento rejected the values (business validation). | Read the text, fix the argument if you can, otherwise report the text to the user. |
| `magento HTTP 429: ...` or `magento HTTP 5xx: ...` | Magento throttled the call or is failing. | Retry at most three times with backoff, then report it. |
| `magento request failed: ...` | The store could not be reached. | Retry once, then report that the store is unreachable. |

A wrong order number or a wrong email/phone is not a tool error: the result has `verified: false` and a `message`.

## Cases

### Verified

Fields are shortened here; see Success fields.

Input:

```json
{
  "order_number": "100000025",
  "verification": "0987654321"
}
```

Output:

```json
{
  "verified": true,
  "order_number": "100000025",
  "status": "processing",
  "status_label": "Đang xử lý / Chuẩn bị hàng"
}
```

### Order not found

Not a tool error. Relay `message`.

Input:

```json
{
  "order_number": "999999999",
  "verification": "0987654321"
}
```

Output:

```json
{
  "verified": false,
  "message": "Không tìm thấy đơn hàng với mã '999999999'. Vui lòng kiểm tra lại mã đơn hàng."
}
```

### Verification does not match

Not a tool error. Do not hint that the order exists.

Input:

```json
{
  "order_number": "100000025",
  "verification": "0900000000"
}
```

Output:

```json
{
  "verified": false,
  "order_number": "100000025",
  "message": "Thông tin xác thực (email hoặc số điện thoại) không khớp với đơn hàng này. Vì lý do bảo mật, vui lòng kiểm tra lại thông tin."
}
```

### Missing verification

Input:

```json
{
  "order_number": "100000025"
}
```

Output:

```json
{
  "content": [
    {
      "type": "text",
      "text": "order_number and verification (email or phone) are required"
    }
  ],
  "isError": true
}
```
