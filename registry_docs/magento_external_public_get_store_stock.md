# magento_external_public_get_store_stock

Check which physical stores (Magento pickup locations) have a product in stock, for guest shoppers without authentication via Magento 2 GraphQL. Optionally narrow by size and color.

This tool is public and does not require authentication or API keys.

## Audience

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Call this tool when a guest shopper asks which store has an item, or whether a size/color is available at a store.
- `sku` comes from a previous product result or the shopper's message; never guess it.
- Show the result by copying `card` verbatim, as JSON, inside an ```inventory_check ... ``` block, then add one or two sentences.
- Store quantities are not public: the card shows availability only. Never state a number of items left.
- If `message` says no store is configured, do not state any store availability.
- Does not require credentials_json or OAuth tokens.

## When to call

A customer asks: "Mẫu này còn ở cửa hàng nào?", "Size M màu đen còn ở Hà Nội không?", "Cửa hàng nào gần em còn hàng?".

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `sku` | yes | string | `"WF-DR-007"` | `magento_external_public_search_products` → `products.items[0].sku` | Product SKU copied exactly from a product result. The parent SKU of a product with colors/sizes is fine: every variant is checked. |
| `size` | no | string | `"M"` | `magento_external_public_get_product` → `products.items[0].available_sizes[]` | Size label exactly as the product lists it (`"S"`, `"M"`, `"XL"`). Omit to check every size. |
| `color` | no | string | `"Đen"` | `magento_external_public_get_product` → `products.items[0].available_colors[]` | Color label exactly as the product lists it, with Vietnamese accents (`"Đen"`, `"Xanh rêu"`). Omit to check every color. |
| `city` | no | string | `"Hà Nội"` | — | City name as the shopper said it; only stores whose city contains it are listed (case-insensitive). Omit to list every store. |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `card` | {...} | `{product, inventory:{inStock, outOfStock}}`, copy verbatim into the inventory_check block |
| `stores_in_stock` | [...] | Stores with the product (store, address, phone, variants) |
| `stores_out_of_stock` | [...] | Stores without it |
| `checked_variants` | 6 | Number of size/color variants checked |

## Error codes

This tool returns no `error_code` field for these failures. A failed call is an MCP tool error: `isError: true` and one plain-text message in `content[0].text`.

| Message | When | What to do |
|---|---|---|
| `sku is required: retry with {"sku": "<product SKU>"} copied from a product result` | `sku` is missing. | Take the SKU from an earlier product result, then call again once. |
| `store_url is required (connect the store under Account → Integrations, or configure MAGENTO_BASE_URL)` | No store is connected and `store_url` was not given. | Stop. Tell the operator the store is not connected. Do not invent a URL. |
| `graphql http <status>: ...` | The store answered the GraphQL call with an HTTP error. | Apologise briefly and offer to try again. Retry at most once. |
| `graphql error: ...` | The store GraphQL endpoint refused the query or the values. | Read the text. Fix the argument when it names one, otherwise apologise and offer to try again. |
| `execute graphql request: ...` | The store could not be reached. | Apologise briefly and offer to try again. |

## Cases

| Case | Result |
|---|---|
| Simple product | One variant checked, stores split into in stock / out of stock |
| Configurable product, no size or color | Every in-stock variant checked, each store lists its variants |
| `size` and `color` given | Only that variant is checked |
| No pickup location configured | `message` set, both lists empty, no `card` |
| `sku` missing | Tool error `sku is required: ...` |
