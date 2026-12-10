# magento_external_public_add_to_cart

Add a product to a guest cart without authentication via Magento 2 GraphQL. Creates a new guest cart automatically when `cart_id` is omitted.

This tool is public and does not require authentication or API keys.

## Audience

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Call this tool when a guest shopper asks to add a product to the cart.
- `sku` is required. Copy it exactly from the product the shopper chose, e.g. "Thêm mẫu WF-SK-013 vào giỏ" → `{"sku": "WF-SK-013"}`.
- Pass `cart_id` when the conversation already has one; otherwise omit it and reuse the `cart_id` returned for later calls.
- Omit `qty` when the shopper gave no number; never send 0 or a negative number. To lower a quantity or remove a product use `magento_external_public_update_cart_item` or `magento_external_public_remove_cart_item`.
- Does not require credentials_json or OAuth tokens.

## When to call

A customer asks: "Thêm mẫu này vào giỏ hàng", "Cho mình 2 cái size M".

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `sku` | yes | string | `"WF-ST-008-BLK-S"` | `magento_external_public_get_product` → `products.items[0].variants[].product.sku` | SKU of the exact item to buy. For a product with colors/sizes (configurable) this is the child SKU of the chosen color + size: find the entry in `variants` whose `attributes` match the shopper's color and size, then copy its `product.sku`. When the product came from `magento_external_public_search_products` searched with color/size, copy `variantSku` (or the `variants[].sku` of the chosen size) instead. The parent SKU (e.g. `"WF-ST-008"`) is rejected with "You need to choose options for your item". For a product without options, pass its own SKU. Never build a SKU by hand or write a placeholder such as `{{...}}` or `${...}`: a value with whitespace, braces, angle brackets, `$` or quotes is refused before any cart is created. |
| `cart_id` | no | string | `"hI7SjzOgLImfHKKjdEqCsbWpYP9kTRWk"` | `magento_external_public_add_to_cart` → `cart_id` | Cart ID copied from an earlier result of this conversation. Omit it only when there is no cart yet; then a new cart is created and its `cart_id` is returned, which you must reuse for every later call. |
| `qty` | no | integer | `1` | — | Whole number ≥ 1 sent as a JSON number (`2`, not `"2"` or `2.5`). Omit when the shopper gave no number (default 1). 0, negative, fractional or non-numeric values are rejected with the tool error `qty must be a whole number of at least 1: ...` and the cart is not touched. |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `cart_id` | "guest-cart-hash" | Cart the item was added to |
| `cart_created` | true | Whether a new cart was created by this call |
| `cart` | {...} | Cart contents after adding |
| `user_errors` | [{"message": "..."}] | Magento errors, e.g. out of stock (only when present) |

## Error codes

This tool returns no `error_code` field for these failures. A failed call is an MCP tool error: `isError: true` and one plain-text message in `content[0].text`.

| Message | When | What to do |
|---|---|---|
| `sku is required: retry with {"sku": "<product SKU>"}` | `sku` is missing. | Take the child SKU of the chosen color and size from `magento_external_public_get_product`, then call again once. |
| `sku "<value>" is not a real SKU (a placeholder or free text was sent): ...` | `sku` is an unresolved reference such as `{{get_product.variant_sku_for_color_X_size_S}}`, or free text. | Call `magento_external_public_get_product`, pick the matching entry of `variant_skus`, and call again with that exact value. The cart is not touched. |
| `qty must be a whole number of at least 1: omit qty to use 1, or ask the shopper how many` | `qty` is 0, negative, fractional or not a number. | Ask the shopper how many, or omit `qty` to add 1. The cart is not touched. |
| `store_url is required (connect the store under Account → Integrations, or configure MAGENTO_BASE_URL)` | No store is connected and `store_url` was not given. | Stop. Tell the operator the store is not connected. Do not invent a URL. |
| `graphql http <status>: ...` | The store answered the GraphQL call with an HTTP error. | Apologise briefly and offer to try again. Retry at most once. |
| `graphql error: ...` | The store GraphQL endpoint refused the query or the values. | Read the text. Fix the argument when it names one, otherwise apologise and offer to try again. |
| `execute graphql request: ...` | The store could not be reached. | Apologise briefly and offer to try again. |

## Cases

### Typical call

Add the child SKU of the chosen color and size. No `cart_id` yet, so a cart is created.

Input:

```json
{
  "sku": "WF-ST-008-BLK-S",
  "qty": 1
}
```

Output:

```json
{
  "cart_id": "hI7SjzOgLImfHKKjdEqCsbWpYP9kTRWk",
  "cart_created": true,
  "cart": {
    "id": "hI7SjzOgLImfHKKjdEqCsbWpYP9kTRWk",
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
  }
}
```

### Store refuses the line

A call that Magento refuses (for example a parent SKU, or out of stock) is not a tool error: `user_errors` lists the reasons. Read it before telling the shopper the item was added; then pick the right child SKU.

Input:

```json
{
  "sku": "WF-ST-008",
  "cart_id": "hI7SjzOgLImfHKKjdEqCsbWpYP9kTRWk"
}
```

Output:

```json
{
  "cart_id": "hI7SjzOgLImfHKKjdEqCsbWpYP9kTRWk",
  "cart_created": false,
  "cart": {
    "total_quantity": 0,
    "items": []
  },
  "user_errors": [
    {
      "message": "..."
    }
  ]
}
```

### Missing sku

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
      "text": "sku is required: retry with {\"sku\": \"<product SKU>\"}"
    }
  ],
  "isError": true
}
```

### Invalid qty

Input:

```json
{
  "sku": "WF-ST-008-BLK-S",
  "qty": 0
}
```

Output:

```json
{
  "content": [
    {
      "type": "text",
      "text": "qty must be a whole number of at least 1: omit qty to use 1, or ask the shopper how many"
    }
  ],
  "isError": true
}
```
