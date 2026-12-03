# magento_external_public_update_cart_item

Change the quantity of a product already in a guest cart via Magento 2 GraphQL.

This tool is public and does not require authentication or API keys.

## Audience

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Call this tool when a guest shopper wants a different quantity of a product already in the cart, e.g. "bớt 1 cái", "đổi thành 3 cái".
- `qty` is the NEW TOTAL quantity of that line, a whole number of at least 1. Read the current quantity first (from the last cart card or `magento_external_public_get_cart`) and compute it: holds 3, shopper wants one less → `qty` 2.
- To take the product out of the cart use `magento_external_public_remove_cart_item`, never `qty` 0.
- Never guess `qty`: if the shopper did not say how many, ask.
- Always pass the real `cart_id` from the conversation. After the call, show the returned `card` in a `cart_view` block.

## When to call

A customer asks: "Bớt cho mình 1 cái", "Đổi áo này thành 3 cái".

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `cart_id` | yes | string | `"hI7SjzOgLImfHKKjdEqCsbWpYP9kTRWk"` | `magento_external_public_add_to_cart` → `cart_id` | Cart ID copied exactly from an earlier result. |
| `sku` | yes | string | `"WF-ST-008-BLK-S"` | `magento_external_public_get_cart` → `card.items[].sku` | SKU of the cart line exactly as the cart shows it (for items with colors/sizes this is the child SKU, not the parent). |
| `qty` | yes | integer | `2` | — | NEW TOTAL quantity of that line, whole number ≥ 1, as a JSON number. The cart holds 3 and the shopper wants one less → `2`. To remove the line use `magento_external_public_remove_cart_item`. |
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
| `qty` is a whole number ≥ 1 | The line gets that quantity |
| `qty` is 0, negative, fractional or not a number | VALIDATION_ERROR, cart unchanged |
| `qty` missing | VALIDATION_ERROR, cart unchanged |
| SKU not in the cart | NOT_FOUND, cart unchanged |
