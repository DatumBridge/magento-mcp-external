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
- Magento requires every word of `search` to match in the same field, so put adjectives, occasions and colors in `style`: "set chân váy duyên dáng" → `{"search": "set chân váy", "style": "duyên dáng"}`.
- If nothing matches every word, the tool retries with the product-type keywords and returns `search_meta.relaxed: true` with `search_used`. Tell the shopper these are the closest matches. Items with `matches_style: true` also match the descriptive words in their name or description; show them first.
- Pass `search: ""` only when filtering purely by `category_id` or price; a call with no filter at all returns an error.
- Do not use this tool to view one product whose SKU is known (e.g. "Xem chi tiết ... (SKU: WF-TP-004)"); call `magento_external_public_get_product` with `sku` instead.

## When to call

A customer asks to find or explore products ("Tìm áo blazer", "Có váy nào dưới 1 triệu không?", "Xem danh mục đồ công sở").

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `search` | yes | string | `"blazer"` | — | Product-type keyword from the shopper's message, one noun phrase: `{"search": "chân váy"}`. Put adjectives, colors and occasions in `style`, not here. Pass `""` only together with `category_id` or a price filter. |
| `style` | no | string | `"duyên dáng"` | — | Descriptive words (style, occasion, color, material): `{"search": "set chân váy", "style": "duyên dáng"}`. Matching items come first with `matches_style: true`. |
| `category_id` | no | string | `"20"` | `magento_external_public_list_categories` → `categoryList[].id` | Category ID as a string, copied from the category list. Never type a category name here. |
| `price_from` | no | number | `200000` | — | Minimum price as a plain number in the store currency (VND): `200000`, not `"200.000đ"`. |
| `price_to` | no | number | `1500000` | — | Maximum price as a plain number in the store currency (VND). |
| `page_size` | no | integer | `20` | — | Products per page, whole number 1–50. Omit to get 20; a value outside 1–50 falls back to 20. |
| `current_page` | no | integer | `1` | — | Page number starting at 1. To see more results, call again with the next number. |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `products` | {"total_count": 10, "items": [...]} | Search results matching criteria |
| `search_meta` | {"requested_search": "set chân váy duyên dáng", "search_used": "set chân váy", "relaxed": true, "style_terms": ["duyên", "dáng"], "style_matched": 0} | How the query was relaxed and ranked |
