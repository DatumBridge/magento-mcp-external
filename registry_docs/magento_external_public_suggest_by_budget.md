# magento_external_public_suggest_by_budget

Suggest in-stock products that fit a shopper's budget and total the savings, for guest shoppers without authentication via Magento 2 GraphQL.

This tool is public and does not require authentication or API keys.

## Audience

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Call this tool when a guest shopper states a total budget and wants offers that fit it.
- `budget` is the total in VND. Do not ask for a budget the shopper has not given.
- Show the result by copying `card` verbatim, as JSON, inside a ```budget_offer ... ``` block, then add one or two sentences. Do not recompute totals: they come from store prices.
- Only in-stock products within the budget are returned; if `message` says none fits, say so and offer the closest direction without inventing products.
- Does not require credentials_json or OAuth tokens.

## When to call

A customer asks: "Em có 3 triệu thì phối được gì?", "Ngân sách 2 triệu có ưu đãi nào không?".

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `budget` | yes | number | `3000000` | — | Total budget as a plain number in VND: "20 triệu" → `20000000`, "3tr5" → `3500000`. No text, no thousands separators, no currency symbol. |
| `search` | no | string | `"đầm"` | — | Product-type keyword (noun) such as `"đầm"`, `"áo"`, `"chân váy"`. Omit to look across the catalog or the category. |
| `style` | no | string | `"dự tiệc"` | — | Occasion or style words, same meaning as `style` in `magento_external_public_search_products`. |
| `category` | no | string | `"đầm"` | — | Category name as the store shows it or the shopper says it (`"áo nữ"`, `"Váy & Đầm"`) or its url_path. The tool finds this store's category ID itself. If nothing fits inside the category, the tool retries once without it and sets `category_dropped`. |
| `category_id` | no | string | `"61"` | `magento_external_public_list_categories` → `categoryList[].id` | Category ID of this store as a string, copied from the category list. IDs differ per store, so prefer `category`. When both are given, `category_id` wins. |
| `max_items` | no | integer | `5` | — | How many different products to pick, whole number 1–12. Omit to let it grow with the budget (about one per 1.5 million, 4 to 12). |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `card` | {...} | `{budget, items, totals}`, copy verbatim into the budget_offer block |
| `items` | [...] | Chosen products in product card format |
| `totals` | {"total":"2,900,000","saved":"600,000"} | Total, original total, saved amount, remaining budget, discount percent |
| `category` | {"requested":"đầm","resolved":true,"id":"5","name":"Váy & Đầm"} | Present when `category` was given: how the name was resolved on this store. |
| `category_dropped` | true | Nothing fit inside the category, so the whole catalog was searched; present the items as closest matches. |

## Error codes

This tool returns no `error_code` field for these failures. A failed call is an MCP tool error: `isError: true` and one plain-text message in `content[0].text`.

| Message | When | What to do |
|---|---|---|
| `budget is required and must be greater than 0: retry with {"budget": 3000000}` | `budget` is missing or not above 0. | Ask the shopper for the budget in VND. Do not guess it. |
| `store_url is required (connect the store under Account → Integrations, or configure MAGENTO_BASE_URL)` | No store is connected and `store_url` was not given. | Stop. Tell the operator the store is not connected. Do not invent a URL. |
| `graphql http <status>: ...` | The store answered the GraphQL call with an HTTP error. | Apologise briefly and offer to try again. Retry at most once. |
| `graphql error: ...` | The store GraphQL endpoint refused the query or the values. | Read the text. Fix the argument when it names one, otherwise apologise and offer to try again. |
| `execute graphql request: ...` | The store could not be reached. | Apologise briefly and offer to try again. |

## Cases

| Case | Result |
|---|---|
| Products fit the budget | Up to `max_items` different products, best discount first, total within budget |
| Nothing in stock fits | `message` set, `items` empty, no `card` |
| `budget` missing or 0 | Tool error `budget is required and must be greater than 0: ...` |
| `search` returns nothing | Search is relaxed to the product-type keywords, then retried |
