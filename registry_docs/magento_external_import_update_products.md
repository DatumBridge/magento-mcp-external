# magento_external_import_update_products

Bulk update existing products in Magento 2 from an Excel (.xlsx) file. Supports partial updates (only specified columns are modified, existing data is preserved). Required column: sku.

The gateway injects `credentials_json` from the connected Magento 2 account. Do not invent a token, paste a secret, or pass `credentials_path` / `credentials_json`. If those fields appear in the schema, omit them.

## Audience

The MCP server decides this row. Weaver reads it on Setup and does not let an admin change it. Anonymous still runs only through a Digital Employee. Anonymous cannot use a connected account, so its token is `none`.

| Who | Token |
|---|---|
| external | required |

## Agent rules

- Call this tool only for the Magento 2 action in the title.
- Only Excel (.xlsx) files are supported; CSV files are not accepted.
- Ensure the input Excel file contains the required identifier column: `sku`.
- `file_path` is required and must point to a valid .xlsx file.
- This tool performs partial updates: only populated columns in the file are modified in Magento; omitted or empty cells leave current product fields untouched.
- If a product SKU does not exist in Magento, it is reported under `failed_items` and does not prevent other products from updating.
- Product images referenced in `image_url` and `additional_images` columns are fetched and uploaded asynchronously.
- On `isError: true`, read `content[0].text`. It is plain text, not an `error_code`. Do not retry a message about the file or `file_path`: fix the input first.
- Row-level failures do not make the call an error: they are listed in `failed_items` (`row`, `sku`, `error`) and `success` is false when any row failed. Report them to the user.
- Scope requirement: Ensure the Magento 2 Integration ACL role has sufficient permissions (`Magento_Catalog::products`).

## When to call

The user asks to update prices, stock quantities, descriptions, or images for existing Magento products using an Excel (.xlsx) file on disk.

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `file_path` | yes | string | "/path/to/price_updates.xlsx" | — | Local file path to the Excel (.xlsx) file on disk or container |
| `offset` | no | integer | 0 | — | Zero-based row offset to start updating from (useful for chunked/batch updates of large files). Default 0 |
| `limit` | no | integer | 50 | — | Maximum number of rows to process in this batch. If 0 or omitted, processes all remaining rows. Prevents timeouts on large files |

**Related tool** (optional): when the user did not supply this id, Deep runs the named producer on the same MCP server and binds the output field (`tool` → `field`, machine-read as `x-datumbridge-related-tool` + `x-datumbridge-output-field` on the JSON Schema property). Leave `—` for free-text, enums, and values only the user can give.

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `success` | true | `false` when any row failed (see `failed_items`). |
| `total_rows` | 1000 | Total number of data rows parsed from the file |
| `offset` | 0 | Starting row index processed in this batch |
| `limit` | 50 | Batch size limit used |
| `processed_count` | 50 | Number of rows processed in this batch |
| `has_more` | true | Whether there are more rows remaining to process |
| `next_offset` | 50 | Offset to pass in the next batch request (0 if has_more is false) |
| `updated_count` | 48 | Number of products successfully updated |
| `failed_count` | 2 | Number of products that failed update |
| `failed_items` | [{"row": 14, "sku": "OLD-ITEM", "error": "Product not found"}] | Details of each failed row with reason |
| `warnings` | ["SKU 'XYZ' image download failed: HTTP 404"] | Non-fatal warnings such as failed image downloads |

## Error codes

This server returns no `error_code` field for these failures. A failed call is an MCP tool error: `isError: true` and one plain-text message in `content[0].text`.

```json
{
  "content": [
    {
      "type": "text",
      "text": "missing required argument 'file_path'"
    }
  ],
  "isError": true
}
```

| Message | When | What to do |
|---|---|---|
| `missing required argument 'file_path'` | `file_path` is missing or empty. | Ask the user for the path of the .xlsx file. Do not guess a path. |
| `Failed to load file: ...` | The file cannot be read from `file_path`. | Check the path with the user, then call again. |
| `Failed to parse file: unsupported file format: only Excel (.xlsx) files are supported` | The file is not an .xlsx workbook. | Ask for an .xlsx file. Use `magento_external_get_product_import_template` for the layout. |
| `Failed to parse file: ...` | The workbook is damaged or its columns are unreadable. | Report the text to the user. |
| `No data rows found in the provided file` | The workbook has a header but no rows. | Ask the user to add rows. |
| `magento credential error: missing required fields [...]` | The gateway injected no usable `credentials_json`. | Stop. Ask the operator to connect the Magento 2 store under Account → Integrations. |

A row that Magento refuses (for example `magento HTTP 400: ...`) is not a tool error: it appears in `failed_items[].error`.

## Cases

### Case 1: Update prices and stock from local Excel file

```json
{
  "file_path": "/workspace/data/price_and_stock_updates.xlsx"
}
```
