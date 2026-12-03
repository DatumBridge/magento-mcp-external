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

| Code | When | What to do |
|---|---|---|
| `VALIDATION_ERROR` | `cart_id`, `sku` or `qty` is missing or invalid | Fix the argument from the conversation or ask the shopper, then retry once |
| `NOT_FOUND` | The SKU is not in the cart, or the cart does not exist | Show the cart with `magento_external_public_get_cart` and ask which item |
| `UPSTREAM_ERROR` | The store GraphQL endpoint failed | Apologise briefly and offer to try again |

## Cases

| Case | Result |
|---|---|
| SKU is in the cart | The whole line is removed |
| SKU not in the cart | NOT_FOUND, cart unchanged |
| Last item removed | Empty cart, `card` with no items |
