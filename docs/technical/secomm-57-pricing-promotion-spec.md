# SECOMM-57 — Pricing & Promotion tools: spec kỹ thuật

Epic: SECOMM-36 (Phase 3) → SECOMM-42 (Tools Magento/Shopify) → **SECOMM-57**
"[P3][Tools] Pricing và Promotion: tạo/sửa sales rule, special price, giá hàng loạt"

Liên quan: SECOMM-67 (đặt giá theo thời gian, lưu giá cũ để hoàn tác), SECOMM-69/71 (phụ thuộc tool tạo sales rule).

Repo: `MCP/magento-mcp`. Pattern bắt buộc theo `internal/tools/*.go` hiện có (xem `promotion_tools.go`,
`category_tools.go`, `product_tools.go`): mỗi tool = `add(name, desc, baseProps(...), required, handler)` trong
`register<Group>Tools`, handler dùng `clientFrom(args)` → `*magento.Client` + map tham số, gọi
`client.Request(ctx, method, path, query, body)`, trả `rawResult(data)` / `jsonResult(obj)` / `mcp.ToolResultError(msg)`.

## 5 tool mới

| # | Tool | File | Method | Endpoint |
|---|---|---|---|---|
| 1 | `magento_external_create_sales_rule` | `promotion_tools.go` | POST | `/salesRules` |
| 2 | `magento_external_update_sales_rule` | `promotion_tools.go` | PUT | `/salesRules/{id}` |
| 3 | `magento_external_generate_coupons` | `promotion_tools.go` | POST | `/coupons/generate` |
| 4 | `magento_external_set_special_price` | `product_tools.go` | GET then PUT | `/products/{sku}` |
| 5 | `magento_external_bulk_update_price` | `product_tools.go` (hoặc file mới `price_tools.go`) | GET (batch) then PUT ×N | `/products` (search) + `/products/{sku}` |

Magento API tham chiếu (xác nhận qua `RuleInterface.php`, `CouponGenerationSpecInterface.php`,
`ConditionInterface.php`, `Model/Data/Rule.php`, `Model/Data/Condition.php`,
`Model/Rule/Condition/{Combine,Address,Product,Product/Combine,Product/Found}.php` của magento/magento2
2.4-develop):
- `coupon_type`: `NO_COUPON` | `SPECIFIC_COUPON` | `AUTO` (chuỗi, không phải số — REST DTO dùng string const).
- `simple_action`: `by_percent` | `by_fixed` | `cart_fixed` | `buy_x_get_y`.
- `simple_free_shipping`: `NONE` | `MATCHING_ITEMS_ONLY` | `FREE_WITH_MATCHING_ITEMS`.
- Coupon generate format: `alphanum` | `alpha` | `num`.
- `website_ids`, `customer_group_ids`: **`int[]`** (`setWebsiteIds(array $websiteIds)` / `setCustomerGroupIds(...)`
  khai `@param int[]`) — KHÔNG phải string array như v1 ban đầu đã viết sai; đã sửa ở bản này (xem "Review bổ
  sung sau v1").
- `condition` / `action_condition`: kiểu `ConditionInterface` — cây lồng nhau gồm `condition_type` (tên class PHP
  đầy đủ, ví dụ `Magento\SalesRule\Model\Rule\Condition\Combine`), `conditions[]` (đệ quy, chỉ node combine có),
  `aggregator_type` (`all`|`any`), `operator`, `attribute_name`, `value`. Node gốc luôn là một node "combine"
  (`aggregator_type` + `conditions[]`, không có `attribute_name`/`operator` ở gốc theo cách Magento Admin tạo,
  nhưng REST DTO không bắt buộc field nào — ta luôn set `aggregator_type: "all"`, `value: "1"` cho node combine
  để khớp với giá trị Magento Admin tự sinh).

## Review bổ sung sau v1 (trước khi deploy) — 3 quyết định đã chốt với người dùng

Sau khi code v1 (5 tool, không có `condition`/`action_condition`, `website_ids`/`customer_group_ids` là
`array[string]`, `bulk_update_price` nhánh `items` không trả `old_price`) được review độc lập, người dùng chỉ ra
3 vấn đề và chốt phạm vi sửa như sau — áp dụng ở bản này:

1. **P1 — Thiếu conditions (lỗ hổng lớn nhất với mục tiêu "brief marketing → rule")**: `create_sales_rule` /
   `update_sales_rule` thêm 4 tham số đơn giản hoá, backend tự build cây `ConditionInterface` — KHÔNG expose cây
   điều kiện tuỳ ý (xem mục 1.1/2 dưới):
   - `condition_category_ids` (`array[integer]`): giới hạn rule áp dụng khi giỏ có sản phẩm thuộc 1 trong các
     category này.
   - `condition_sku_list` (`array[string]`): giới hạn rule áp dụng khi giỏ có 1 trong các SKU này.
   - `condition_min_subtotal` (`number`): giỏ phải có `base_subtotal >= giá trị` (trước khi giảm giá).
   - `condition_min_qty` (`number`): giỏ phải có tổng số lượng sản phẩm (`total_qty`) `>= giá trị`.
   Có thể dùng kết hợp nhiều tham số cùng lúc (AND — `aggregator_type: "all"`). Không cung cấp tham số nào →
   không set `condition`/`action_condition` (giữ hành vi v1: rule áp dụng toàn giỏ).
2. **P1 — Kiểu ID sai**: `website_ids`/`customer_group_ids` đổi từ `array[string]` sang `array[integer]`;
   handler parse bằng hàm mới `intSliceArg` (tương tự `stringSliceArg` nhưng ra `[]int`), build JSON gửi Magento
   là mảng số (không phải mảng chuỗi).
3. **P2 — Rollback `bulk_update_price` nhánh `items` không có `old_price`**: thêm 1 lượt GET batch giá hiện tại
   cho các SKU trong `items` (tái dùng logic GET batch đã viết cho nhánh `skus`+`percent`, factor thành hàm
   chung `lookupCurrentPrices(client, skus)`), để `results[]` luôn có `old_price` bất kể gọi bằng `items` hay
   `skus`+`percent`.

### 1.1 Cây điều kiện được build (chi tiết)

Hằng số `condition_type` dùng (file `promotion_tools.go`):

```go
const (
    conditionTypeCombine        = `Magento\SalesRule\Model\Rule\Condition\Combine`
    conditionTypeProductFound   = `Magento\SalesRule\Model\Rule\Condition\Product\Found`
    conditionTypeProductCombine = `Magento\SalesRule\Model\Rule\Condition\Product\Combine`
    conditionTypeProduct        = `Magento\SalesRule\Model\Rule\Condition\Product`
    conditionTypeAddress        = `Magento\SalesRule\Model\Rule\Condition\Address`
)
```

- **`rule["condition"]`** (eligibility — khi nào rule áp dụng cho giỏ hàng), node gốc luôn
  `conditionTypeCombine` với `aggregator_type: "all"`, `value: "1"`, `conditions` gồm (chỉ thêm node nào có
  tham số tương ứng):
  - Nếu có `condition_category_ids` và/hoặc `condition_sku_list`: 1 node con
    `conditionTypeProductFound` (nghĩa Magento: "nếu một sản phẩm trong giỏ khớp N điều kiện con") chứa các
    node `conditionTypeProduct` (`attribute_name: "category_ids"`, `operator: "()"`, `value: "12,15"` — nhiều
    category nối bằng dấu phẩy cho operator "is one of"; tương tự `attribute_name: "sku"` cho SKU list).
  - Nếu có `condition_min_subtotal`: node `conditionTypeAddress` (`attribute_name: "base_subtotal"`,
    `operator: ">="`, `value: "<min_subtotal>"`).
  - Nếu có `condition_min_qty`: node `conditionTypeAddress` (`attribute_name: "total_qty"`, `operator: ">="`,
    `value: "<min_qty>"`).
  - Không có tham số nào trong 4 → không set `rule["condition"]`.
- **`rule["action_condition"]`** (giới hạn sản phẩm nào trong giỏ được áp dụng giảm giá), chỉ set khi có
  `condition_category_ids` và/hoặc `condition_sku_list` (category/SKU product-level); node gốc
  `conditionTypeProductCombine` chứa trực tiếp các node `conditionTypeProduct` ở trên (không bọc thêm
  `Product\Found`, vì `action_condition` không cần ngữ nghĩa "if an item is found", mà cần ngữ nghĩa "match
  these per-item conditions" — đúng theo cách `Product\Combine` được dùng làm `newChildSelectOptions` của
  `SalesRule\Model\Rule\Condition\Combine`). `condition_min_subtotal`/`condition_min_qty` KHÔNG đưa vào
  `action_condition`: một ngưỡng cấp giỏ hàng không cho biết sản phẩm nào trong giỏ được giảm giá, nên bỏ qua ở
  đây — chỉ gate eligibility trong `condition`.

Hàm build (tóm tắt, xem code thật `promotion_tools.go`):

```go
func buildSalesRuleConditions(categoryIDs []int, skuList []string, minSubtotal float64, hasMinSubtotal bool, minQty float64, hasMinQty bool) (condition, actionCondition map[string]interface{})
```

`update_sales_rule`: khi người gọi cung cấp **ít nhất 1** trong 4 tham số condition, build lại toàn bộ
`condition`/`action_condition` (ghi đè hoàn toàn field cũ trên object GET được, không merge từng node con — đơn
giản hơn và tránh lỗi hợp nhất cây lồng nhau sai cấu trúc); không cung cấp tham số nào trong 4 → giữ
`condition`/`action_condition` hiện có của rule nguyên vẹn (không đụng tới).

## 1. magento_external_create_sales_rule

POST `/rest/V1/salesRules`, body `{"rule": {...}}`.

### Parameters

| Name | Required | Type | Default | Note |
|---|---|---|---|---|
| `name` | yes | string | — | Tên rule |
| `website_ids` | yes | array[integer] | — | Website IDs, ví dụ `[1]` |
| `customer_group_ids` | yes | array[integer] | — | Customer group IDs, ví dụ `[0,1,2,3]` |
| `simple_action` | yes | string | — | `by_percent` \| `by_fixed` \| `cart_fixed` \| `buy_x_get_y` |
| `discount_amount` | yes | number | — | % hoặc số tiền tuỳ `simple_action` |
| `description` | no | string | "" | |
| `condition_category_ids` | no | array[integer] | — | Xem mục "Review bổ sung sau v1" |
| `condition_sku_list` | no | array[string] | — | Xem mục "Review bổ sung sau v1" |
| `condition_min_subtotal` | no | number | — | Xem mục "Review bổ sung sau v1" |
| `condition_min_qty` | no | number | — | Xem mục "Review bổ sung sau v1" |
| `coupon_type` | no | string | `NO_COUPON` | `NO_COUPON` \| `SPECIFIC_COUPON` \| `AUTO` |
| `coupon_code` | no | string | — | Bắt buộc khi `coupon_type=SPECIFIC_COUPON` |
| `uses_per_coupon` | no | integer | — | |
| `uses_per_customer` | no | integer | — | |
| `discount_qty` | no | number | — | Số lượng tối đa áp dụng giảm giá |
| `discount_step` | no | integer | — | Dùng cho `buy_x_get_y` |
| `apply_to_shipping` | no | boolean | false | |
| `is_active` | no | boolean | true | |
| `from_date` | no | string (YYYY-MM-DD) | — | |
| `to_date` | no | string (YYYY-MM-DD) | — | |
| `stop_rules_processing` | no | boolean | false | |
| `simple_free_shipping` | no | string | `NONE` | |

Handler: validate required (`name`, `website_ids`, `customer_group_ids`, `simple_action`, `discount_amount` →
nếu thiếu bất kỳ, trả lỗi `"name, website_ids, customer_group_ids, simple_action and discount_amount are required"`).
Build `rule` map chỉ gồm field có giá trị + field required. Gọi `POST /salesRules`. Trả `rawResult(data)`.

Output: `rule_id, name, is_active, coupon_type, simple_action, discount_amount`.

**`successTools` map — KHÔNG thêm `create_sales_rule` vào đó.** `successTools` (xem `registry.go`) chỉ dùng cho
tool mà response Magento không tự có field `success`/đã rõ kết quả, để `formatToolDescription` tự thêm
`Outputs: ..., success`. Ở đây response `rawResult(data)` là object `rule` thật của Magento (có `rule_id` làm
bằng chứng đã tạo) — nếu Magento trả thêm field `success` nào đó thì ghi trực tiếp field đó vào chuỗi
`toolOutputs`, không đăng ký tool vào `successTools` (tránh robot thêm `success` hai lần / không khớp
`docs_schema_test.go`).

## 2. magento_external_update_sales_rule

**Quyết định sau review (rủi ro quan trọng — xem "Rủi ro"):** KHÔNG PUT partial trực tiếp. Flow bắt buộc là
**GET trước → merge field mới vào object đầy đủ → PUT toàn bộ**, giống `set_special_price`, vì
`SalesRuleRepository::save()` là module khác với `ProductRepository`, không có gì đảm bảo Magento giữ nguyên
field không gửi (rủi ro: PUT chỉ gửi `discount_amount` có thể vô tình set `is_active=false` về default nếu
Magento hydrate DTO thiếu field về mặc định — tắt nhầm promotion đang chạy).

Flow:
1. `GET /salesRules/{rule_id}` lấy object `rule` đầy đủ hiện tại.
2. Thiếu `rule_id` → lỗi `"rule_id is required"`. Not found → trả nguyên lỗi Magento (404).
3. Merge: với mỗi field người gọi cung cấp (key có mặt trong args và != nil), ghi đè lên object GET được.
   - String/number fields: dùng `strArg`/`floatArg`/`intArg` — chỉ ghi đè khi `m[key]` tồn tại.
   - Bool fields (`is_active`, `apply_to_shipping`, `stop_rules_processing`): dùng cờ "provided" rõ ràng:
     ```go
     for _, k := range []string{"is_active", "apply_to_shipping", "stop_rules_processing"} {
         if v, ok := m[k]; ok && v != nil {
             rule[k] = boolArg(m, k, false)
         }
     }
     ```
   - Array fields (`website_ids`, `customer_group_ids`): `intSliceArg(m, key)`, chỉ ghi đè khi slice không rỗng.
   - Condition fields (`condition_category_ids`, `condition_sku_list`, `condition_min_subtotal`,
     `condition_min_qty`): nếu người gọi cung cấp **ít nhất 1** trong 4 (kiểm tra bằng `m[key]` có mặt), build
     lại toàn bộ `rule["condition"]`/`rule["action_condition"]` bằng `buildSalesRuleConditions(...)` và GHI ĐÈ
     (không merge node con); không cung cấp tham số nào trong 4 → giữ nguyên `condition`/`action_condition` đọc
     được từ GET.
4. PUT `/salesRules/{rule_id}` với `{"rule": rule}` (object đầy đủ sau merge).

### Parameters

| Name | Required | Type | Note |
|---|---|---|---|
| `rule_id` | yes | string | |
| `name` | no | string | |
| `description` | no | string | |
| `website_ids` | no | array[integer] | |
| `customer_group_ids` | no | array[integer] | |
| `condition_category_ids` | no | array[integer] | Cung cấp bất kỳ tham số condition nào sẽ build lại toàn bộ cây condition/action_condition |
| `condition_sku_list` | no | array[string] | |
| `condition_min_subtotal` | no | number | |
| `condition_min_qty` | no | number | |
| `coupon_type` | no | string | |
| `coupon_code` | no | string | |
| `uses_per_coupon` | no | integer | |
| `uses_per_customer` | no | integer | |
| `simple_action` | no | string | |
| `discount_amount` | no | number | |
| `discount_qty` | no | number | |
| `discount_step` | no | integer | |
| `apply_to_shipping` | no | boolean | |
| `is_active` | no | boolean | |
| `from_date` | no | string | |
| `to_date` | no | string | |
| `stop_rules_processing` | no | boolean | |
| `simple_free_shipping` | no | string | |

Output: `rule_id, name, is_active, coupon_type, simple_action, discount_amount`.

## 3. magento_external_generate_coupons

POST `/rest/V1/coupons/generate`, body `{"couponSpec": {rule_id, format, quantity, length, prefix, suffix,
delimiter_at_every, delimiter}}`. Response Magento trả về là **array** các coupon code (string[]), không phải
object — handler phải tự bọc lại thành object để nhất quán với convention `jsonResult`.

### Parameters

| Name | Required | Type | Default | Note |
|---|---|---|---|---|
| `rule_id` | yes | string | — | Rule phải có `coupon_type=SPECIFIC_COUPON` (không phải `AUTO`, không phải `NO_COUPON`) để generate coupon cụ thể theo yêu cầu này |
| `quantity` | no | integer | 1 | |
| `length` | no | integer | 12 | |
| `format` | no | string | `alphanum` | `alphanum` \| `alpha` \| `num` |
| `prefix` | no | string | — | |
| `suffix` | no | string | — | |
| `delimiter_at_every` | no | integer | — | |
| `delimiter` | no | string | — | |

Lỗi khi thiếu `rule_id`: `"rule_id is required"`.
Handler: build `couponSpec`, gọi POST, parse `data` thành `[]string`, trả
`jsonResult(map[string]interface{}{"coupon_codes": codes, "count": len(codes)})`.

Output: `coupon_codes, count`.

**Case `coupon_type` không phải `SPECIFIC_COUPON`**: không GET rule trước để kiểm tra (tốn round-trip), để
Magento tự trả lỗi 400/422. Doc `.md` (mục Error codes/Cases) phải ghi rõ: nếu Magento trả lỗi dạng
"coupon type ... does not support..." hoặc tương tự, hướng dẫn agent gọi `magento_external_get_sales_rule` để
xem `coupon_type` thực tế của rule trước khi thử lại — không lặp lại `generate_coupons` nhiều lần với cùng tham
số khi gặp lỗi 400/422 (đây là lỗi nghiệp vụ, không phải lỗi tạm thời).

## 4. magento_external_set_special_price

Mục tiêu: đặt/huỷ giá khuyến mãi theo khung thời gian, luôn trả giá cũ để phục vụ hoàn tác (SECOMM-67).

Flow:
1. `GET /products/{sku}` lấy `price` và `custom_attributes` hiện tại (`special_price`, `special_from_date`,
   `special_to_date`) — tái dùng cách đọc `custom_attributes` đã có trong `product_tools.go` (so khớp
   `attribute_code == "special_price"` …).
2. Validate: phải có `special_price` **hoặc** `clear=true`; nếu không có gì để làm → lỗi.
3. Build `custom_attributes` mới:
   - Có `special_price`: set `special_price` = giá trị, `special_from_date`/`special_to_date` nếu được cung cấp
     (format `YYYY-MM-DD`, tái dùng `normalizeImportDate` nếu export được, else dùng chuỗi trực tiếp).
   - `clear=true`: set `special_price`, `special_from_date`, `special_to_date` = `""` (chuỗi rỗng — cách Magento
     xoá attribute qua API, không phải omit).
4. `PUT /products/{sku}` với `{"product": {"sku": sku, "custom_attributes": [...]}}`.
5. Trả về giá cũ + giá mới + `price` (giá gốc, không đổi).

### Parameters

| Name | Required | Type | Note |
|---|---|---|---|
| `sku` | yes | string | |
| `special_price` | no* | number | Giá khuyến mãi mới |
| `special_from_date` | no | string (YYYY-MM-DD) | |
| `special_to_date` | no | string (YYYY-MM-DD) | |
| `clear` | no | boolean | `true` để huỷ special price đang áp dụng |

(*) `special_price` hoặc `clear=true`: bắt buộc phải có ít nhất một trong hai.

Lỗi: thiếu `sku` → `"sku is required"`; thiếu cả `special_price` và `clear` → `"special_price or clear is required"`.

Output: `sku, price, old_special_price, old_special_from_date, old_special_to_date, special_price, special_from_date, special_to_date, success`.

## 5. magento_external_bulk_update_price

Cập nhật giá hàng loạt theo 1 trong 2 cách: (a) danh sách `items` SKU + giá tuyệt đối, hoặc (b) danh sách `skus` +
`percent` (tăng/giảm % so với giá hiện tại). Không dùng file Excel/CSV (khác với `import_update_products`) — đây
là tool nhanh cho một lượt SKU gọn do agent/người dùng chỉ định trực tiếp trong hội thoại.

Flow (cả 2 nhánh đều GET giá cũ trước PUT — sửa theo review bổ sung, xem mục "Review bổ sung sau v1" điểm 3):
- Factor chung: hàm `lookupCurrentPrices(client, skus) (map[string]float64, error)` GET theo batch
  (searchCriteria `sku in (...)`, giống `checkExistingSKUs` trong `import_product_tools.go`) để lấy giá hiện tại
  từng SKU — dùng chung cho cả 2 nhánh dưới đây.
- Nếu `items` có giá trị: gọi `lookupCurrentPrices` với các SKU trong `items`; mỗi phần tử `{sku, price}` → PUT
  giá đó, gán `oldPrice`/`hasOld` từ kết quả lookup (SKU không tìm thấy trong lookup vẫn PUT theo giá được cung
  cấp, nhưng không có `old_price` trong kết quả — khác nhánh `skus`+`percent`, nơi SKU không tìm thấy là lỗi).
- Ngược lại, nếu `skus` + `percent` có giá trị: gọi `lookupCurrentPrices` với `skus`, tính
  `new_price = round(old_price * (1 + percent/100), 2)`, rồi PUT từng SKU. SKU không tìm thấy → lỗi
  `"sku '<sku>' not found in Magento"` trong `failed_items` (không PUT).
- Giới hạn tối đa 100 SKU/lần gọi (tránh timeout 30s của `ctx()`); vượt quá → lỗi yêu cầu chia nhỏ.
- Dùng worker pool (giống `import_product_tools.go`, mặc định 6 worker, có thể đọc `MAGENTO_IMPORT_CONCURRENCY`)
  để PUT song song.

### Parameters

| Name | Required | Type | Note |
|---|---|---|---|
| `items` | no* | array[object `{sku, price}`] | Giá tuyệt đối theo từng SKU |
| `skus` | no* | array[string] | Dùng với `percent` |
| `percent` | no* | number | % thay đổi so với giá hiện tại (âm = giảm, dương = tăng) |

(*) Phải cung cấp `items`, hoặc cả `skus` và `percent`. Không cung cấp cách nào → lỗi
`"items, or skus and percent, are required"`. Cung cấp `items` lẫn `skus`/`percent` cùng lúc → ưu tiên `items`,
bỏ qua `skus`/`percent` (ghi vào `warnings`).

Lỗi: quá 100 SKU → `"at most 100 skus or items per call"`.

### Response

```json
{
  "total_items": 3,
  "updated_count": 2,
  "failed_count": 1,
  "failed_items": [{"sku": "SKU-X", "error": "magento HTTP 404: ..."}],
  "results": [{"sku": "SKU-A", "old_price": 100000, "new_price": 90000}],
  "success": false
}
```

Output: `total_items, updated_count, failed_count, failed_items, results, success`.

## Đăng ký & tài liệu (bắt buộc cho cả 5 tool)

1. `internal/tools/registry.go`:
   - Thêm vào `toolOutputs` (output fields ở trên).
   - `rule_id` đã có `paramRelated` (`magento_external_list_sales_rules` → `items[0].rule_id`) — áp dụng tự động
     cho `rule_id` trong `update_sales_rule`/`generate_coupons`.
   - `sku` đã có `paramRelated` chung — áp dụng tự động cho `set_special_price`.
2. `registry_docs/<tool_name>.md` cho mỗi tool, theo khuôn mẫu `magento_external_assign_category_product.md`
   (Audience/Agent rules/When to call/Parameters/Success fields/Error codes/Cases). Bảng Parameters và Success
   fields phải khớp chính xác với schema và `toolOutputs` — `docs_schema_test.go` kiểm tra điều này.
3. `design.md`: cập nhật mục "Promotions & Coupons" (3 → 5 tool) và tổng số tool.
4. `docs/technical/MCP_TOOL_SPECIFICATION.md`: thêm 5 dòng vào bảng Tools, cập nhật số lượng tool (hiện ghi sai
   là 27 — không sửa số cũ trong phạm vi SECOMM-57, chỉ thêm đúng 5 dòng mới và để lại ghi chú việc số liệu tổng
   đã lỗi thời từ trước, ngoài phạm vi task này trừ khi người dùng yêu cầu).
5. `internal/tools/tools_test.go`: `TestRegisterFullScopeByDefault` kiểm tra đúng số tool đăng ký (hiện 71) →
   cập nhật thành 76 và thêm 5 tool mới vào `wantedTools`.
6. **Unit test bắt buộc cho mỗi tool mới (5/5)**: tối thiểu 1 test happy-path (dùng `httptest.NewServer` giả
   Magento, theo pattern các test hiện có trong `tools_test.go`/`product_tools_test.go`) + 1 test missing-required
   (gọi handler thiếu field bắt buộc, assert `isError: true` và nội dung lỗi đúng chuỗi đã định nghĩa ở trên).
   Không coi bước "test" của workflow là xong nếu thiếu test cho bất kỳ tool nào trong 5 tool.

## Error handling (theo convention chung của repo)

- Thiếu required field: `mcp.ToolResultError("<field list> are required")` (không gọi Magento).
- Lỗi Magento: trả nguyên `err.Error()` từ `client.Request` (đã có format `magento HTTP <code>: <msg>` hoặc
  `magento request failed: ...`).
- Không tự retry trong handler — agent retry theo rule ở tài liệu (`429`/`5xx` tối đa 3 lần).

## Rủi ro / giới hạn đã biết

- Magento sales rule PUT có merge theo field hay không tuỳ phiên bản Commerce/Open Source; nếu môi trường thật
  cho thấy PUT yêu cầu đủ field, cần bổ sung GET trước khi PUT (giống cách `set_special_price` làm) — ghi chú lại
  trong error case của doc để agent biết cách xử lý khi gặp lỗi "required field" bất ngờ.
- `bulk_update_price` hỗ trợ rollback cho cả 2 nhánh gọi (`items` và `skus`+`percent`): `results[].old_price`
  luôn có mặt khi SKU tìm thấy trong Magento; muốn hoàn tác, gọi lại `bulk_update_price` với
  `items: [{sku, price: old_price}, ...]` lấy từ lần gọi trước.
- Tập điều kiện hỗ trợ (`condition_category_ids`, `condition_sku_list`, `condition_min_subtotal`,
  `condition_min_qty`) là tập con đơn giản hoá, KHÔNG thay thế toàn bộ UI "Conditions" của Magento Admin (không
  hỗ trợ: operator khác `()`/`>=`, thuộc tính tuỳ ý khác category/sku/subtotal/qty, kết hợp `any` thay vì `all`,
  điều kiện lồng nhiều cấp tuỳ ý). Đủ cho nhu cầu phổ biến "brief marketing → rule" (giảm giá theo danh
  mục/sản phẩm/ngưỡng tối thiểu); nhu cầu phức tạp hơn cần mở rộng `buildSalesRuleConditions` hoặc một task riêng
  nhận cây điều kiện tuỳ ý.
- `update_sales_rule` ghi đè toàn bộ `condition`/`action_condition` khi có bất kỳ tham số condition nào — không
  hỗ trợ merge thêm 1 điều kiện vào cây hiện có (ví dụ rule đã có `condition_min_subtotal`, gọi lại chỉ với
  `condition_category_ids` sẽ XOÁ `condition_min_subtotal` khỏi rule). Agent/người dùng phải gửi lại đủ các giới
  hạn muốn giữ trong 1 lần gọi — đã ghi trong `registry_docs/magento_external_update_sales_rule.md` (Agent
  rules).
- Website/customer group ID sai kiểu (v1 gửi string) đã sửa thành `int[]` đúng `RuleInterface`, nhưng chưa có
  lượt gọi thật (`jenkins run` + verify qua Playwright) để xác nhận Magento REST chấp nhận; verify khi deploy.
