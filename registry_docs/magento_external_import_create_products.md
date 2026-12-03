# magento_external_import_create_products

Bulk import and create new products in Magento 2 from an Excel (.xlsx) file. Automatically downloads and uploads product images from URLs. Required columns: sku, name, price.

The gateway injects `credentials_json` from the connected Magento 2 account. Do not invent a token, paste a secret, or pass `credentials_path` / `credentials_json`. If those fields appear in the schema, omit them.

## Audience

The MCP server decides this row. Weaver reads it on Setup and does not let an admin change it. Anonymous still runs only through a Digital Employee. Anonymous cannot use a connected account, so its token is `none`.

| Who | Token |
|---|---|
| external | required |

## Agent rules

- Call this tool only for the Magento 2 action in the title.
- Only Excel (.xlsx) files are supported; CSV files are not accepted.
- Ensure the input Excel file contains the minimum required columns: `sku`, `name`, `price`.
- `file_path` is required and must point to a valid .xlsx file.
- Products with SKUs that already exist in the Magento store are skipped to prevent overwriting existing data; use `magento_external_import_update_products` to modify existing products.
- Product images referenced in `image_url` and `additional_images` columns are fetched and uploaded asynchronously; image failures are returned in `warnings` and do not fail product creation.
- On `isError: true`, read `content[0].text`. It is plain text, not an `error_code`. Do not retry a message about the file or `file_path`: fix the input first.
- Row-level failures do not make the call an error: they are listed in `failed_items` (`row`, `sku`, `error`) and `success` is false when any row failed. Report them to the user.
- Scope requirement: Ensure the Magento 2 Integration ACL role has sufficient permissions (`Magento_Catalog::products`).

## When to call

The user asks to import or create multiple products from an Excel (.xlsx) file on disk into Magento 2.

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `file_path` | yes | string | "/path/to/products.xlsx" | — | Local file path to the Excel (.xlsx) file on disk or container |
| `skip_existing` | no | boolean | true | — | If true, products whose SKU already exists in Magento will be skipped with a warning instead of failing the row. Useful when linking existing products or retrying partial imports. Default false |
| `skip_images` | no | boolean | false | — | If true, completely skips downloading and uploading product images and videos. Greatly speeds up product creation. Default false |
| `defer_images` | no | boolean | false | — | If true, products and configurable links are created immediately while images are queued and uploaded asynchronously in the background. Prevents client timeouts. Check progress via `magento_external_get_media_import_status`. Default false |
| `smart_chunking` | no | boolean | true | — | If true, automatically adjusts the batch boundary so that no Configurable Parent-Child group is split across batches. Default true |
| `offset` | no | integer | 0 | — | Zero-based row offset to start importing from (useful for chunked/batch imports of large files). Default 0 |
| `limit` | no | integer | 25 | — | Maximum number of rows to process in this batch (e.g. 25 or 50). If 0 or omitted, processes all remaining rows. Prevents timeouts on large files |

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
| `created_count` | 49 | Number of products successfully created |
| `failed_count` | 1 | Number of products that failed validation or creation |
| `failed_items` | [{"row": 5, "sku": "ABC", "error": "Price required"}] | Details of each failed row with reason |
| `warnings` | ["SKU 'XYZ' image download failed: HTTP 404"] | Non-fatal warnings such as failed image downloads |
| `configurable_links` | {"TSHIRT-RED-PARENT": ["TSHIRT-RED-S", "TSHIRT-RED-M"]} | Map of configurable parent SKUs to their linked child product SKUs |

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

### Case 1: Import products from local Excel file

```json
{
  "file_path": "/workspace/data/new_products.xlsx"
}
```
