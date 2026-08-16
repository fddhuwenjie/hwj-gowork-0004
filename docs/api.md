# API 文档

所有请求和响应均使用 JSON 格式。时间字段采用 RFC3339 格式字符串，如 `2024-01-01T10:00:00Z`。

## 1. 创建批次

### 请求

`POST /batches`

```json
{
  "batch_id": "B001",
  "bottle_ids": ["BTL001", "BTL002"]
}
```

- `batch_id`: 批次唯一标识，必填。
- `bottle_ids`: 该批次包含的采样瓶编号数组，必填，不能为空且不能重复。

### 响应

成功：`201 Created`

```json
{
  "id": "B001",
  "created_at": "2024-01-01T00:00:00Z",
  "bottle_ids": ["BTL001", "BTL002"]
}
```

错误：
- `400 Bad Request`：请求体格式错误、字段缺失或存在重复瓶编号。
- `409 Conflict`：批次 ID 已存在或瓶编号已被其他批次占用。

完成交接的采样瓶可加入新批次；状态仍为 available、assigned 或 sampled 的采样瓶不能同时加入其他批次。

## 2. 列出所有批次

### 请求

`GET /batches`

### 响应

成功：`200 OK`

```json
[
  {
    "id": "B001",
    "created_at": "2024-01-01T00:00:00Z",
    "bottle_ids": ["BTL001", "BTL002"]
  }
]
```

## 3. 领用采样瓶

### 请求

`POST /bottles/assign`

```json
{
  "bottle_id": "BTL001",
  "assignee": "张三"
}
```

- `bottle_id`: 采样瓶编号，必填。
- `assignee`: 领用人，必填。

### 响应

成功：`200 OK`

```json
{
  "id": "BTL001",
  "batch_id": "B001",
  "status": "assigned",
  "assigned_to": "张三",
  "assigned_at": "2024-01-01T10:00:00Z"
}
```

错误：
- `400 Bad Request`：请求体格式错误。
- `404 Not Found`：瓶不存在。
- `409 Conflict`：瓶状态不是 available（例如已被领用或已进入后续流程）。

## 4. 登记采样

### 请求

`POST /bottles/sample`

```json
{
  "bottle_id": "BTL001",
  "river": "长江",
  "sampler": "李四",
  "sampled_at": "2024-01-01T12:00:00Z"
}
```

- `bottle_id`: 采样瓶编号，必填。
- `river`: 河段名称，必填。
- `sampler`: 采样人，必填。
- `sampled_at`: 采样时间，可选，默认为服务器当前时间。若提供，则不能早于领用时间。

### 响应

成功：`200 OK`

```json
{
  "id": "BTL001",
  "batch_id": "B001",
  "status": "sampled",
  "assigned_to": "张三",
  "assigned_at": "2024-01-01T10:00:00Z",
  "sample_info": {
    "river": "长江",
    "sampler": "李四",
    "sampled_at": "2024-01-01T12:00:00Z"
  }
}
```

错误：
- `400 Bad Request`：请求体格式错误或时间格式错误。
- `404 Not Found`：瓶不存在。
- `409 Conflict`：瓶状态不是 assigned，或采样时间早于领用时间。

## 5. 交接入库

### 请求

`POST /bottles/handover`

```json
{
  "bottle_id": "BTL001",
  "handed_over_by": "李四",
  "received_by": "王五",
  "handed_over_at": "2024-01-02T09:00:00Z"
}
```

- `bottle_id`: 采样瓶编号，必填。
- `handed_over_by`: 交出人，必填。
- `received_by`: 接收人，必填。
- `handed_over_at`: 交接时间，可选，默认为服务器当前时间。

### 响应

成功：`200 OK`

```json
{
  "id": "BTL001",
  "batch_id": "B001",
  "status": "handed_over",
  "assigned_to": "张三",
  "assigned_at": "2024-01-01T10:00:00Z",
  "sample_info": {
    "river": "长江",
    "sampler": "李四",
    "sampled_at": "2024-01-01T12:00:00Z"
  },
  "handover_info": {
    "handed_over_by": "李四",
    "received_by": "王五",
    "handed_over_at": "2024-01-02T09:00:00Z"
  }
}
```

错误：
- `400 Bad Request`：请求体格式错误。
- `404 Not Found`：瓶不存在。
- `409 Conflict`：瓶状态不是 sampled（已交接或未采样），或交接时间早于采样时间。

## 6. 按河段查询待检测样品

### 请求

`GET /samples/pending?river=长江`

- `river`: 河段名称，必填。

### 响应

成功：`200 OK`

返回状态为 `sampled` 且河段匹配的瓶子数组。

```json
[
  {
    "id": "BTL001",
    "batch_id": "B001",
    "status": "sampled",
    "assigned_to": "张三",
    "assigned_at": "2024-01-01T10:00:00Z",
    "sample_info": {
      "river": "长江",
      "sampler": "李四",
      "sampled_at": "2024-01-01T12:00:00Z"
    }
  }
]
```

错误：
- `400 Bad Request`：缺少 river 参数。
