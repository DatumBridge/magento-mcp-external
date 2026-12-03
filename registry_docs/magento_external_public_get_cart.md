# magento_external_public_get_cart

Retrieve guest cart contents and totals without authentication via Magento 2 GraphQL.

This tool is public and does not require authentication or API keys.

## Audience

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Call this tool when a guest shopper asks to view their cart.
- `cart_id` is required. Use the `cart_id` returned earlier by `magento_external_public_add_to_cart` or `magento_external_public_create_cart`.
- If the conversation has no `cart_id`, the shopper has no cart yet; do not call this tool.
- Does not require credentials_json or OAuth tokens.

## When to call

A customer asks: "Xem giỏ hàng của tôi", "Giỏ hàng có gì rồi?".

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `cart_id` | yes | string | `"hI7SjzOgLImfHKKjdEqCsbWpYP9kTRWk"` | `magento_external_public_add_to_cart` → `cart_id` | Cart ID copied exactly from an earlier result. If the conversation has none, the shopper has no cart: do not call. |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `cart_id` | "guest-cart-hash" | Guest cart ID |
| `cart` | {...} | Items, quantities, prices and grand total |
| `card` | {...} | `cart_view` card: `items` (sku, name, price, quantity, lineTotal, imageUrl), `totalQuantity`, `subtotal`, `total`. Copy it verbatim into a ```cart_view block; never recompute totals. An empty cart gives a card with no items. |

## Error codes

This tool returns no `error_code` field for these failures. A failed call is an MCP tool error: `isError: true` and one plain-text message in `content[0].text`.

| Message | When | What to do |
|---|---|---|
| `cart_id is required: retry with {"cart_id": "..."} from magento_external_public_add_to_cart or magento_external_public_create_cart` | `cart_id` is missing. | Use the `cart_id` of this conversation. With none, the shopper has no cart: do not call. |
| `store_url is required (connect the store under Account → Integrations, or configure MAGENTO_BASE_URL)` | No store is connected and `store_url` was not given. | Stop. Tell the operator the store is not connected. Do not invent a URL. |
| `graphql http <status>: ...` | The store answered the GraphQL call with an HTTP error. | Apologise briefly and offer to try again. Retry at most once. |
| `graphql error: ...` | The store GraphQL endpoint refused the query or the values. | Read the text. Fix the argument when it names one, otherwise apologise and offer to try again. |
| `execute graphql request: ...` | The store could not be reached. | Apologise briefly and offer to try again. |

## Cases

### Typical call

Copy `card` verbatim into a `cart_view` block.

Input:

```json
{
  "cart_id": "hI7SjzOgLImfHKKjdEqCsbWpYP9kTRWk"
}
```

Output:

```json
{
  "cart_id": "hI7SjzOgLImfHKKjdEqCsbWpYP9kTRWk",
  "cart": {
    "total_quantity": 1,
    "items": [
      {
        "id": "101",
        "quantity": 1,
        "product": {
          "sku": "WF-ST-008-BLK-S"
        }
      }
    ]
  },
  "card": {
    "items": [
      {
        "sku": "WF-ST-008-BLK-S",
        "quantity": 1
      }
    ],
    "totalQuantity": 1
  }
}
```

### Missing cart_id

Input:

```json
{}
```

Output:

```json
{
  "content": [
    {
      "type": "text",
      "text": "cart_id is required: retry with {\"cart_id\": \"...\"} from magento_external_public_add_to_cart or magento_external_public_create_cart"
    }
  ],
  "isError": true
}
```
