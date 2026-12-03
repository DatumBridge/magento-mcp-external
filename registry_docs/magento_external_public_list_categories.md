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
