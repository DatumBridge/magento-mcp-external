# magento_external_public_create_cart

Create a new empty guest cart without authentication via Magento 2 GraphQL.

This tool is public and does not require authentication or API keys.

## Audience

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Call this tool only when a guest shopper explicitly asks for a new, empty cart.
- To add a product, call `magento_external_public_add_to_cart` directly; it creates a cart on its own when `cart_id` is omitted.
- Does not require credentials_json or OAuth tokens.

## When to call

A customer asks: "Tạo giỏ hàng mới".

## Parameters

This tool takes no required parameters. Pass `{}`.

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `cart_id` | "guest-cart-hash" | ID of the new guest cart |

## Error codes

This tool returns no `error_code` field for these failures. A failed call is an MCP tool error: `isError: true` and one plain-text message in `content[0].text`.

| Message | When | What to do |
|---|---|---|
| `store_url is required (connect the store under Account → Integrations, or configure MAGENTO_BASE_URL)` | No store is connected and `store_url` was not given. | Stop. Tell the operator the store is not connected. Do not invent a URL. |
| `graphql http <status>: ...` | The store answered the GraphQL call with an HTTP error. | Apologise briefly and offer to try again. Retry at most once. |
| `graphql error: ...` | The store GraphQL endpoint refused the query or the values. | Read the text. Fix the argument when it names one, otherwise apologise and offer to try again. |
| `execute graphql request: ...` | The store could not be reached. | Apologise briefly and offer to try again. |

This tool takes no required argument, so it has no `... is required` message.

## Cases

### Typical call

The shopper asked for a new, empty cart.

Input:

```json
{}
```

Output:

```json
{
  "cart_id": "hI7SjzOgLImfHKKjdEqCsbWpYP9kTRWk",
  "message": "Guest cart created successfully"
}
```

### Store not connected

No `store_url` and no connected store: the call fails.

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
      "text": "store_url is required (connect the store under Account → Integrations, or configure MAGENTO_BASE_URL)"
    }
  ],
  "isError": true
}
```
