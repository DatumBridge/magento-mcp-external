# magento_external_public_get_outfit

Retrieve outfit styling recommendations (cross-sell items), similar alternatives (up-sell items), and accessories (related items) for a product SKU without authentication via Magento 2 GraphQL.

This tool is public and does not require authentication or API keys.

## Audience

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Call this tool when an unauthenticated guest shopper asks for styling advice, outfit pairings, accessories, or similar items.
- Does not require credentials_json or OAuth tokens.

## When to call

A customer asks: "Áo này phối với quần hay túi xách nào?", "Gợi ý set đồ công sở với áo này", "Mẫu này hết size thì có mẫu nào tương tự không?".

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `sku` | yes | string | `"BLZ-01"` | `magento_external_public_search_products` → `products.items[0].sku` | SKU of the product the shopper is looking at, copied exactly from a product result. |
| `type` | no | string | `"crosssell"` | — | One of `crosssell` (outfit pairing), `upsell` (similar items), `related` (accessories) or `all`. Omit to get `all`. Lowercase, exactly as written. |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `crosssell_outfit` | [...] | Outfit pairing items |
| `upsell_alternatives` | [...] | Alternative similar items |
| `related_accessories` | [...] | Accessory items |
| `source_sku` | "BLZ-01" | The SKU that was asked for |
| `source_name` | "Blazer ..." | Name of that product |
| `total` | 3 | Number of items across the returned lists |

## Error codes

This tool returns no `error_code` field for these failures. A failed call is an MCP tool error: `isError: true` and one plain-text message in `content[0].text`.

| Message | When | What to do |
|---|---|---|
| `sku is required` | `sku` is missing. | Take the SKU from a product result, then call again once. |
| `store_url is required (connect the store under Account → Integrations, or configure MAGENTO_BASE_URL)` | No store is connected and `store_url` was not given. | Stop. Tell the operator the store is not connected. Do not invent a URL. |
| `graphql http <status>: ...` | The store answered the GraphQL call with an HTTP error. | Apologise briefly and offer to try again. Retry at most once. |
| `graphql error: ...` | The store GraphQL endpoint refused the query or the values. | Read the text. Fix the argument when it names one, otherwise apologise and offer to try again. |
| `execute graphql request: ...` | The store could not be reached. | Apologise briefly and offer to try again. |

## Cases

### Typical call

`type` limits the result to one list; `all` (the default) returns all three.

Input:

```json
{
  "sku": "BLZ-01",
  "type": "crosssell"
}
```

Output:

```json
{
  "source_sku": "BLZ-01",
  "source_name": "...",
  "crosssell_outfit": [
    {
      "sku": "PNT-02",
      "name": "..."
    }
  ],
  "total": 1
}
```

### Product not found

An unknown SKU is not a tool error: `message` is set and `items` is empty. Tell the shopper; do not invent a product.

Input:

```json
{
  "sku": "NOPE-01"
}
```

Output:

```json
{
  "sku": "NOPE-01",
  "message": "Product not found",
  "items": []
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
