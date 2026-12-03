# magento_external_get_product_import_template

Generate standard Excel (.xlsx) import template file with sample data and column definitions for creating or updating products in Magento 2.

The gateway injects `credentials_json` from the connected Magento 2 account. Do not invent a token, paste a secret, or pass `credentials_path` / `credentials_json`. If those fields appear in the schema, omit them.

## Audience

The MCP server decides this row. Weaver reads it on Setup and does not let an admin change it. Anonymous still runs only through a Digital Employee. Anonymous cannot use a connected account, so its token is `none`.

| Who | Token |
|---|---|
| external | required |

## Agent rules

- Call this tool only for the Magento 2 action in the title. Do not guess missing IDs or SKUs.
- Use this tool before importing products to retrieve valid column headers, data formats, and sample rows in Excel (.xlsx) format.
- This tool has no required argument. Any `type` other than `update` returns the `create` template, so the call does not fail on a wrong `type`.
- On `isError: true`, read `content[0].text`. It is plain text, not an `error_code`.
- Scope requirement: Ensure the Magento 2 Integration ACL role has sufficient permissions (`Magento_Catalog::products`).

## When to call

The user asks for a template, sample file, or guideline on how to prepare an Excel (.xlsx) file to import products into Magento 2.

## Parameters

| Name | Required | Type | Sample | Related tool | Meaning |
|---|---|---|---|---|---|
| `type` | no | string | "create" | — | Template type: 'create' for adding new products, or 'update' for modifying existing products (default 'create') |

**Related tool** (optional): when the user did not supply this id, Deep runs the named producer on the same MCP server and binds the output field (`tool` → `field`, machine-read as `x-datumbridge-related-tool` + `x-datumbridge-output-field` on the JSON Schema property). Leave `—` for free-text, enums, and values only the user can give.

## Success fields

| Name | Sample | Meaning |
|---|---|---|
| `success` | true | Always true when the workbook was generated. |
| `format` | "xlsx" | File format generated ("xlsx") |
| `filename` | "magento_product_create_template.xlsx" | Recommended filename |
| `file_base64` | "UEsDBBQAAAAIA..." | Base64-encoded Microsoft Excel (.xlsx) workbook content |
| `fields_guide` | {"sku": "Product SKU..."} | Detailed dictionary explaining each supported field and formatting rules |

## Error codes

This server returns no `error_code` field for these failures. A failed call is an MCP tool error: `isError: true` and one plain-text message in `content[0].text`.

```json
{
  "content": [
    {
      "type": "text",
      "text": "failed to generate Excel workbook: <reason>"
    }
  ],
  "isError": true
}
```

| Message | When | What to do |
|---|---|---|
| `failed to generate Excel workbook: ...` | The .xlsx file could not be written. | Call again once; if it fails again, report the text to the user. |

This tool does not read credentials, so no credential or `magento HTTP` error is possible.

## Cases

### Case 1: Retrieve create template as Excel (.xlsx)

```json
{
  "type": "create"
}
```

### Case 2: Retrieve update template as Excel (.xlsx)

```json
{
  "type": "update"
}
```
