# magento_external_get_related_products

Retrieve related, cross-sell, or up-sell products linked to a product SKU for outfit styling, bundle recommendations, or alternative suggestions.

The gateway injects `credentials_json` from the connected Magento 2 account. Do not invent a token, paste a secret, or pass `credentials_path` / `credentials_json`. If those fields appear in the schema, omit them.

## Audience

The MCP server decides this row. Weaver reads it on Setup and does not let an admin change it. Anonymous still runs only through a Digital Employee. Anonymous cannot use a connected account, so its token is `none`.

| Who | Token |
|---|---|
| external | required |

## Agent rules

- Call this tool when a customer is inquiring about what goes well with a product (mix & match / outfit styling), similar products, or upgrades.
- Default `link_type` is `crosssell` for outfit and accessory pairing.
- Scope requirement: Ensure the Magento 2 Integration ACL role has sufficient permissions (`Magento_Catalog::products`).

## When to call

The customer asks for styling advice, outfit recommendations ("Áo này phối với gì?", "Gợi ý đồ mặc kèm"), or related items for a specific product SKU.

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `sku` | yes | string | "SHIRT-WHT-M" | `magento_external_list_products` → `items[0].sku` | Product SKU to find linked products for |
| `link_type` | no | string | "crosssell" | — | Link type: crosssell (styling/bundle), related, or upsell |
| `limit` | no | integer | 4 | — | Maximum number of linked products to return |

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `source_sku` | "SHIRT-WHT-M" | The SKU queried |
| `link_type` | "crosssell" | Link type returned |
| `items` | [{"sku": "PANT-BLK", "name": "Pants", "price": 450000}] | List of linked product details |
| `total_count` | 1 | Number of linked products returned |

## Error codes

This server returns no `error_code` field for these failures. A failed call is an MCP tool error: `isError: true` and one plain-text message in `content[0].text`.

| Message | When | What to do |
|---|---|---|
| `sku is required` | `sku` is missing. | Take the SKU from a product result, then call again. |
| `link_type must be one of: 'crosssell', 'related', 'upsell'` | `link_type` is something else. | Use one of the three values, lowercase. |
| `Failed to fetch <link_type> links for SKU '<sku>': magento HTTP 404: ...` | The SKU does not exist on the store. | Find a valid SKU with `magento_external_list_products`. Never invent one. |
| `Failed to parse Magento product links: ...` | Magento answered with something that is not a link list. | Report the text to the user. |
| `magento HTTP 401: ...` or `magento HTTP 403: ...` | Magento rejected the credentials, or the integration role lacks the permission. | Stop. Re-connect the store, or ask the store administrator to grant the resource in Magento Admin. |
| `magento HTTP 400: ...` or `magento HTTP 422: ...` | Magento rejected the values (business validation). | Read the text, fix the argument if you can, otherwise report the text to the user. |
| `magento HTTP 429: ...` or `magento HTTP 5xx: ...` | Magento throttled the call or is failing. | Retry at most three times with backoff, then report it. |
| `magento request failed: ...` | The store could not be reached. | Retry once, then report that the store is unreachable. |

A product with no links is not a tool error: `items` is empty, `total_count` is 0.

## Cases

### Typical call

Input:

```json
{
  "sku": "SHIRT-WHT-M",
  "link_type": "crosssell",
  "limit": 4
}
```

Output:

```json
{
  "source_sku": "SHIRT-WHT-M",
  "link_type": "crosssell",
  "items": [
    {
      "sku": "PANT-BLK",
      "name": "Pants",
      "price": 450000
    }
  ],
  "total_count": 1
}
```

### No links set

Not a tool error. `link_type` defaults to `crosssell`.

Input:

```json
{
  "sku": "SHIRT-WHT-M"
}
```

Output:

```json
{
  "source_sku": "SHIRT-WHT-M",
  "link_type": "crosssell",
  "items": [],
  "total_count": 0,
  "message": "Sản phẩm 'SHIRT-WHT-M' hiện chưa có liên kết crosssell nào được thiết lập."
}
```

### Missing sku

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
      "text": "sku is required"
    }
  ],
  "isError": true
}
```

### Unknown link_type

Input:

```json
{
  "sku": "SHIRT-WHT-M",
  "link_type": "bundle"
}
```

Output:

```json
{
  "content": [
    {
      "type": "text",
      "text": "link_type must be one of: 'crosssell', 'related', 'upsell'"
    }
  ],
  "isError": true
}
```
