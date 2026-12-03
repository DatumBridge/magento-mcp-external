# magento_external_public_remove_cart_item

Remove a product from a guest cart via Magento 2 GraphQL.

This tool is public and does not require authentication or API keys.

## Audience

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Call this tool when a guest shopper wants a product out of the cart, e.g. "bỏ cái đầm ra", "xoá món này".
- To only lower the quantity use `magento_external_public_update_cart_item`; if the shopper wants zero of an item, remove it.
- Always pass the real `cart_id` from the conversation. After the call, show the returned `card` in a `cart_view` block.

## When to call

A customer asks: "Bỏ áo này khỏi giỏ", "Xoá chân váy đi".

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `cart_id` | yes | string | `"hI7SjzOgLImfHKKjdEqCsbWpYP9kTRWk"` | `magento_external_public_add_to_cart` → `cart_id` | Cart ID copied exactly from an earlier result. |
| `sku` | yes | string | `"WF-ST-008-BLK-S"` | `magento_external_public_get_cart` → `card.items[].sku` | SKU of the cart line exactly as the cart shows it (child SKU for items with colors/sizes). |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `cart_id` | "guest-cart-hash" | Guest cart ID |
| `cart` | {...} | Cart contents after the change |
| `card` | {...} | `cart_view` card: copy it verbatim into a ```cart_view block; never recompute totals. After the last item is removed the card has no items. |

## Error codes

This tool returns no `error_code` field for these failures. A failed call is an MCP tool error: `isError: true` and one plain-text message in `content[0].text`.

| Message | When | What to do |
|---|---|---|
| `cart_id is required: retry with {"cart_id": "..."} from magento_external_public_add_to_cart` | `cart_id` is missing. | Use the `cart_id` of this conversation. With none, the shopper has no cart: do not call. |
| `sku is required: retry with the SKU of the cart item, as magento_external_public_get_cart shows it` | `sku` is missing. | Read the cart with `magento_external_public_get_cart` and copy the SKU of the line. |
| `cart not found: use the cart_id returned when the cart was created` | The store has no cart with this `cart_id`. | Do not retry with the same ID. |
| `product <sku> is not in the cart: nothing was changed` | No cart line has this SKU. | Show the cart with `magento_external_public_get_cart` and ask which item. |
| `store_url is required (connect the store under Account → Integrations, or configure MAGENTO_BASE_URL)` | No store is connected and `store_url` was not given. | Stop. Tell the operator the store is not connected. Do not invent a URL. |
| `graphql http <status>: ...` | The store answered the GraphQL call with an HTTP error. | Apologise briefly and offer to try again. Retry at most once. |
| `graphql error: ...` | The store GraphQL endpoint refused the query or the values. | Read the text. Fix the argument when it names one, otherwise apologise and offer to try again. |
| `execute graphql request: ...` | The store could not be reached. | Apologise briefly and offer to try again. |

## Cases

| Case | Result |
|---|---|
| SKU is in the cart | The whole line is removed |
| SKU not in the cart | Tool error `product <sku> is not in the cart: nothing was changed` |
| Last item removed | Empty cart, `card` with no items |
