# magento_external_public_get_product

Retrieve full product details by SKU for guest shoppers without authentication via Magento 2 GraphQL. Includes description, image gallery, available sizes, colors, swatches, and stock status.

This tool is public and does not require authentication or API keys.

## Audience

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Call this tool when an unauthenticated guest shopper asks for details, sizes, colors, material, or stock of a specific product SKU.
- Does not require credentials_json or OAuth tokens.

## When to call

A customer asks to view product details, check size availability, view product pictures, or inspect fabric/material description.

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `sku` | yes | string | `"WF-SK-013"` | `magento_external_public_search_products` → `products.items[0].sku` | SKU copied exactly (case and dashes) from a search result, a card, or the shopper's message, e.g. "Xem chi tiết … (SKU: WF-TP-004)" → `{"sku": "WF-TP-004"}`. Pass the parent SKU to get all colors, sizes and the child SKU of every combination in `variants`. |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `products` | {"items": [{"sku": "WF-SK-013", "name": "...", "stock_status": "IN_STOCK"}]} | Full product details. The JSON is compact (no indentation) and each item starts with `sku`, `name`, `variant_skus`, `variants`, then the other fields in alphabetical order. |
| `products.items[0].variant_skus` | ["WF-DR-010-OLV-S", "WF-DR-010-OLV-M"] | Child SKU of every color/size combination, only for a configurable product. To buy one, pick the entry of `variants` whose `attributes` match the shopper's color and size and use its `product.sku`. |
| `products.items[0].variants` | [{"attributes": [...], "product": {"sku": "WF-DR-010-OLV-S", "stock_status": "IN_STOCK", "image_url": "..."}}] | One entry per color/size combination with its own `product` (`id`, `sku`, `name`, `price_range`, `stock_status`, `image_url`, `url`). A variant's `image`, `small_image` and `media_gallery` are not repeated: use its `image_url`, or `color_images[].gallery` for the pictures of its color. |
| `products.items[0].configurable_options` | [{"attribute_code": "color", "values": [...]}] | Colors and sizes on offer, also summarised in `available_colors`, `available_sizes`, `colors` and `color_images`. Listed once (there is no `configurable_product_options` copy). |

## Error codes

This tool returns no `error_code` field for these failures. A failed call is an MCP tool error: `isError: true` and one plain-text message in `content[0].text`.

| Message | When | What to do |
|---|---|---|
| `sku is required` | `sku` is missing. | Take the SKU from a search result or the shopper's message, then call again once. |
| `store_url is required (connect the store under Account → Integrations, or configure MAGENTO_BASE_URL)` | No store is connected and `store_url` was not given. | Stop. Tell the operator the store is not connected. Do not invent a URL. |
| `graphql http <status>: ...` | The store answered the GraphQL call with an HTTP error. | Apologise briefly and offer to try again. Retry at most once. |
| `graphql error: ...` | The store GraphQL endpoint refused the query or the values. | Read the text. Fix the argument when it names one, otherwise apologise and offer to try again. |
| `execute graphql request: ...` | The store could not be reached. | Apologise briefly and offer to try again. |

## Cases

### Typical call

For a configurable product `items[0].variants[]` lists each color/size with its own `product.sku`, and `items[0].variant_skus` lists those SKUs flat.

Input:

```json
{
  "sku": "WF-SK-013"
}
```

Output:

```json
{
  "products": {
    "items": [
      {
        "sku": "WF-SK-013",
        "name": "...",
        "stock_status": "IN_STOCK"
      }
    ]
  }
}
```

### SKU not found

An unknown SKU is not a tool error: `items` is empty. Tell the shopper; do not invent a product.

Input:

```json
{
  "sku": "NOPE-01"
}
```

Output:

```json
{
  "products": {
    "items": []
  }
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
      "text": "sku is required"
    }
  ],
  "isError": true
}
```
