# magento_external_public_list_categories

Retrieve category hierarchy for guest shoppers to explore styles and catalog tree without authentication via Magento 2 GraphQL.

This tool is public and does not require authentication or API keys.

## Audience

| Who | Token |
|---|---|
| anonymous | none |

## Agent rules

- Call this tool when an unauthenticated guest shopper asks to browse product categories or styles.
- Does not require credentials_json or OAuth tokens.

## When to call

A customer asks to view the shop's department or category tree ("Shop có những nhóm hàng nào?").

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `category_id` | no | string | `"2"` | `magento_external_public_list_categories` → `categoryList[].id` | Parent category ID as a string, taken from an earlier category list. Omit to start from the root of the catalog. |
| `store_url` | no | string | "https://store.com" | — | Optional override. When omitted, the tool uses the Magento store connected under Account → Integrations (`credentials_json.base_url`), then `MAGENTO_BASE_URL`. Normally omit it. |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `categoryList` | [...] | Category hierarchy |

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

No `category_id`: the root of the catalog.

Input:

```json
{}
```

Output:

```json
{
  "categoryList": [
    {
      "id": "2",
      "name": "...",
      "children": []
    }
  ]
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
