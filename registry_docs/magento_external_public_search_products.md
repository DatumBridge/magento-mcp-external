# magento_external_public_search_products

Search and list products for guest shoppers without authentication via Magento 2 GraphQL. Supports keyword search, category filter, price range, and returns product attributes with website stock status (IN_STOCK / OUT_OF_STOCK).

This tool is public and does not require authentication or API keys.

## Audience

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Call this tool when an unauthenticated guest shopper asks to search, browse, or filter products by name, keyword, category, or price range.
- Does not require credentials_json or OAuth tokens.
- `search` is required. Always fill it with the product-type keyword from the shopper's message, e.g. "Tìm áo blazer" → `{"search": "blazer"}`, "Có chân váy nào không?" → `{"search": "chân váy"}`.
- Magento requires every word of `search` to match in the same field, so put adjectives and occasions in `style`: "set chân váy duyên dáng" → `{"search": "set chân váy", "style": "duyên dáng"}`.
- When the shopper names a color or a size, pass it in `color` / `size` and keep `search` as the product type: "đầm màu đen" → `{"search": "đầm", "color": "đen"}`, "đầm size S" → `{"search": "đầm", "size": "S"}`. Each item is then one color of one parent product (same `sku` and `name`, different `color`) with only the matching children in `variants`, or `variantSku` when exactly one child matches. Show a product once and offer its colors; never read an item as a different product.
- When the shopper only names the product type ("mua đầm"), omit `color` and `size`: the result is parent products only, with `inStock`, and no `variants`.
- An item with `inStock: false` is out of stock: show it as "Hết hàng" and never offer to add it to the cart. Use `variantSku` as `sku` for `magento_external_public_add_to_cart`.
- Empty `items` with `color` / `size` means no match among the products checked (`variant_filter.parents_checked`), not that the shop does not sell it: offer `variant_filter.available_colors` / `available_sizes`, or the next page when `more_parents` is true.
- If nothing matches every word, the tool retries with the product-type keywords and returns `search_meta.relaxed: true` with `search_used`. Tell the shopper these are the closest matches. Items with `matches_style: true` also match the descriptive words in their name or description; show them first.
- Pass `search: ""` only when filtering purely by `category` / `category_id` or price; a call with no filter at all returns an error.
- Do not use this tool to view one product whose SKU is known (e.g. "Xem chi tiết ... (SKU: WF-TP-004)"); call `magento_external_public_get_product` with `sku` instead.

## When to call

A customer asks to find or explore products ("Tìm áo blazer", "Có váy nào dưới 1 triệu không?", "Xem danh mục đồ công sở").

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `search` | yes | string | `"blazer"` | — | Product-type keyword from the shopper's message, one noun phrase: `{"search": "chân váy"}`. Put adjectives and occasions in `style` and colors or sizes in `color` / `size`, not here. Pass `""` only together with `category` / `category_id` or a price filter. |
| `color` | no | string | `"đen"` | — | Color the shopper asked for, one or several values separated by a comma or "hoặc", each at most 40 characters. Vietnamese and English names match ("đen" = "black"); a color also matches the first word of a compound label ("đỏ" matches "Đỏ rượu vang") when no label equals it. "đen" does not match "Trắng đen". With `color` or `size` each page checks at most 20 parent products. |
| `size` | no | string | `"S"` | — | Size the shopper asked for, one or several values separated by a comma or "hoặc", such as `"S"`, `"size M"`, `"free size"`, `"38"`. Compared as a whole: `S` does not match `XS`; `XXL` equals `2XL`. |
| `style` | no | string | `"duyên dáng"` | — | Descriptive words (style, occasion, material; colors and sizes go in `color` / `size`): `{"search": "set chân váy", "style": "duyên dáng"}`. Matching items come first with `matches_style: true`. |
| `category` | no | string | `"áo nữ"` | — | Category name as the store shows it or the shopper says it (`"áo nữ"`, `"Váy & Đầm"`, `"Luxury Designer Collection"`) or its url_path. The tool finds this store's category ID itself, so never guess IDs. No such category: the whole catalog is searched and `search_meta.category.available_categories` lists names to retry with. Category found but no product matches: the tool retries once without it and sets `search_meta.category_dropped`. |
| `category_id` | no | string | `"20"` | `magento_external_public_list_categories` → `categoryList[].id` | Category ID of this store as a string, only when copied from the category list. IDs differ per store, so prefer `category`. When both are given, `category_id` wins. |
| `price_from` | no | number | `200000` | — | Minimum price as a plain number in the store currency (VND): `200000`, not `"200.000đ"`. |
| `price_to` | no | number | `1500000` | — | Maximum price as a plain number in the store currency (VND). With `color` or `size` the range applies to the parent price (lowest child price); a child can cost more. |
| `page_size` | no | integer | `20` | — | Products per page, whole number 1–50. Omit to get 20; a value outside 1–50 falls back to 20. With `color` or `size` it is the maximum number of items returned. |
| `current_page` | no | integer | `1` | — | Page number starting at 1. To see more results, call again with the next number. With `color` or `size` it pages over parent products, 20 per page; `variant_filter.more_parents` tells whether another page exists. |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `products` | {"total_count": 10, "items": [...]} | Search results matching criteria |
| `search_meta` | {"requested_search": "set chân váy duyên dáng", "search_used": "set chân váy", "relaxed": true, "style_terms": ["duyên", "dáng"], "style_matched": 0} | How the query was relaxed and ranked |
| `products.items[].inStock` | true | Parent or child group has stock; `false` means out of stock |
| `products.items[].variants` | [{"sku": "WF-DR-007-BLK-S", "color": "Đen", "size": "S", "inStock": true}] | With `color` / `size` only: matching children, at most 12 |
| `products.items[].matchedColors` | ["Đen", "Trắng"] | With `color` / `size` only: every color of the parent that has a matching child, at most 6 |
| `search_meta.variant_filter` | {"color": ["đen"], "parents_checked": 20, "entries": 6, "more_parents": true} | With `color` / `size` only: what was checked, `skipped_simple`, `skipped_no_attribute`, `truncated`, `error` when the color/size lookup failed |
| `search_meta.category` | {"requested":"áo nữ","resolved":true,"id":"4","name":"Áo nữ"} | Present when `category` was given: how the name was resolved on this store. `resolved:false` comes with `available_categories`, names to retry with. |
| `search_meta.category_dropped` | true | The category had no match, so the whole catalog was searched; `category_note` says to present the items as closest matches. |

## Error codes

This tool returns no `error_code` field for these failures. A failed call is an MCP tool error: `isError: true` and one plain-text message in `content[0].text`.

| Message | When | What to do |
|---|---|---|
| `search is required: retry with {"search": "<product keyword from the shopper's message>"} (or pass category / category_id / price_from / price_to). To view a product by SKU, call magento_external_public_get_product with {"sku": "..."}` | `search`, `category`, `category_id`, `price_from` and `price_to` are all empty. | Take one noun phrase from the shopper's message and call again once. To open one product use `magento_external_public_get_product`. |
| `store_url is required (connect the store under Account → Integrations, or configure MAGENTO_BASE_URL)` | No store is connected and `store_url` was not given. | Stop. Tell the operator the store is not connected. Do not invent a URL. |
| `graphql http <status>: ...` | The store answered the GraphQL call with an HTTP error. | Apologise briefly and offer to try again. Retry at most once. |
| `graphql error: ...` | The store GraphQL endpoint refused the query or the values. | Read the text. Fix the argument when it names one, otherwise apologise and offer to try again. |
| `execute graphql request: ...` | The store could not be reached. | Apologise briefly and offer to try again. |

## Cases

### Typical call

Input:

```json
{
  "search": "blazer",
  "price_to": 1500000
}
```

Output:

```json
{
  "products": {
    "total_count": 1,
    "items": [
      {
        "sku": "BLZ-01",
        "name": "..."
      }
    ]
  },
  "search_meta": {
    "requested_search": "blazer",
    "search_used": "blazer"
  }
}
```

### Color and size

Input:

```json
{
  "search": "đầm",
  "color": "đen"
}
```

Output:

```json
{
  "products": {
    "total_count": 1,
    "items": [
      {
        "id": "WF-DR-007",
        "sku": "WF-DR-007",
        "name": "...",
        "price": "890,000",
        "currency": "đ",
        "inStock": true,
        "color": "Đen",
        "variantSku": "",
        "variants": [
          {"sku": "WF-DR-007-BLK-S", "color": "Đen", "size": "S", "inStock": true},
          {"sku": "WF-DR-007-BLK-M", "color": "Đen", "size": "M", "inStock": false}
        ]
      }
    ]
  },
  "search_meta": {
    "variant_filter": {"color": ["đen"], "parents_checked": 1, "entries": 1}
  }
}
```

Stock depends on the store setting "Display Out of Stock Products": when it is off, Magento does not return out-of-stock children.

### Nothing to search for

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
      "text": "search is required: retry with {\"search\": \"<product keyword from the shopper's message>\"} (or pass category / category_id / price_from / price_to). To view a product by SKU, call magento_external_public_get_product with {\"sku\": \"...\"}"
    }
  ],
  "isError": true
}
```
