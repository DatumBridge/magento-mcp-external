# magento_external_public_compare_products

Compare 2 to 4 products side by side for guest shoppers without authentication via Magento 2 GraphQL: price, discount, stock status, colors, sizes and a short description.

This tool is public and does not require authentication or API keys.

## Audience

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Call this tool when a guest shopper asks to compare products or to choose between them.
- `skus` needs 2 to 4 different SKUs copied from earlier product results; never invent a SKU.
- Show the result by copying `card` verbatim, as JSON, inside a ```product_compare ... ``` block, then add one or two sentences on the main difference. Do not repeat the table in text.
- SKUs listed in `not_found` must be mentioned to the shopper, not replaced.
- Does not require credentials_json or OAuth tokens.

## When to call

A customer asks: "So sánh hai mẫu này giúp em", "Mẫu nào rẻ hơn?", "Chọn giữa đầm A và đầm B".

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `skus` | yes | array of string | `["WF-DR-007","WF-DR-011"]` | `magento_external_public_search_products` → `products.items[].sku` | 2 to 4 DIFFERENT SKUs as a JSON array of strings, each copied exactly from earlier product results. A comma separated string (`"WF-DR-007,WF-DR-011"`) is also accepted. Never invent a SKU: unknown ones come back in `not_found`. |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `card` | {...} | `{products:[...], highlights}`, copy verbatim into the product_compare block |
| `highlights` | {"lowestPrice":"WF-DR-007"} | SKUs with the lowest price and the biggest discount |
| `not_found` | ["X-1"] | Requested SKUs the store does not have |
| `total` | 2 | Number of products compared |

## Error codes

| Code | When | What to do |
|---|---|---|
| `VALIDATION_ERROR` | A required argument is missing or invalid | Fix the argument from the shopper's message or a product result and retry once |
| `NOT_FOUND` | The SKU does not exist in the store | Tell the shopper; never invent a product |
| `RATE_LIMIT` | The store answered 429 | Retry at most three times with exponential backoff |
| `UPSTREAM_ERROR` | The store GraphQL endpoint failed | Apologise briefly and offer to try again |

## Cases

| Case | Result |
|---|---|
| 2 to 4 SKUs found | `card` with one entry per product |
| Fewer than 2 SKUs given | VALIDATION_ERROR |
| More than 4 SKUs given | VALIDATION_ERROR |
| Some SKUs missing | `not_found` lists them, the rest are compared |
| Fewer than 2 found | `message` set, no `card` |
