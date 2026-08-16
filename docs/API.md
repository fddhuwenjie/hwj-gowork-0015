# API 文档

本服务提供以下 HTTP JSON 接口。

## 通用说明

- 基础路径：`/`
- 请求和响应体均为 JSON 格式，UTF-8 编码。
- 时间格式：RFC3339，例如 `2024-01-01T10:00:00Z`。

## 健康检查

### GET /health

响应：
```json
{"status":"ok"}
```

## 电台管理

### POST /stations

请求体：
```json
{"name":"电台名称"}
```

成功响应（201）：
```json
{"id":"st_161234567890","name":"电台名称"}
```

### GET /stations

响应（200）返回电台数组：
```json
[{"id":"st_161234567890","name":"电台名称"}]
```

## 呼号管理

### POST /callsigns

请求体：
```json
{"name":"呼号名称"}
```

成功响应（201）类似电台。

### GET /callsigns

返回呼号列表。

## 班次管理

### POST /shifts

请求体：
```json
{
  "station_id": "st_xxx",
  "callsign_id": "cs_xxx",
  "start": "2024-01-01T10:00:00Z",
  "end": "2024-01-01T12:00:00Z"
}
```

成功响应（201）返回创建的班次对象，包含自增 `id`。

### POST /shifts/{id}/checkin

请求体（可选）：
```json
{"time":"2024-01-01T10:05:00Z"}
```
若不提供 `time`，则使用服务器当前时间。

成功响应（200）返回更新后的班次。

### POST /shifts/{id}/end

请求体（可选）：
```json
{"time":"2024-01-01T11:00:00Z"}
```
若不提供 `time`，则使用服务器当前时间。用于提前结束班次。

成功响应（200）返回更新后的班次。

## 占用查询

### GET /occupancy?callsign_id={callsign_id}&from={from_time}&to={to_time}

- `callsign_id`：必填。
- `from`、`to`：可选，RFC3339 时间，用于过滤时间范围。

响应（200）返回按开始时间和班次 ID 升序排列的班次数组。
