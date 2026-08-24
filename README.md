# 植物养护（plant-care）

纯 Go 标准库实现的植物养护记录后端服务。零第三方依赖，开箱即跑。

## 功能特性

- **植物管理**：记录植物名称、品种、位置、种植日期，健康状态机（healthy/attention/sick/dormant）。
- **浇水记录**：记录浇水量与时间，支持浇水提醒（距上次浇水超过阈值提醒）。
- **施肥记录**：记录有机/化学/液体肥料施肥量与时间。
- **病虫害记录**：记录病虫害类型、严重程度与处理方式，状态机（active → resolved）。
- **养护统计**：按植物汇总浇水/施肥/病虫害数量。

## 技术栈

- Go 1.22+，仅使用标准库 `net/http`
- 标准工程分层：`cmd` / `internal`（app/config/model/store/service/handler）/ `pkg`
- 内存存储，线程安全（`sync.RWMutex`）

## 运行

```bash
# 在 origin/ 目录下
go run ./cmd/server

# 或指定端口
PORT=9090 go run ./cmd/server
```

服务默认监听 `:8080`。环境变量：`PORT`、`ADDR`、`MAX_PAGE_SIZE`、`WATER_REMINDER_DAYS`、`LOG_LEVEL`。

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/plants` | 创建植物 |
| GET | `/api/plants` | 分页查询植物（`status`/`keyword`） |
| GET | `/api/plants/stats` | 植物状态统计 |
| GET | `/api/plants/{id}` | 获取植物详情 |
| GET | `/api/plants/{id}/care` | 植物养护统计 |
| GET | `/api/plants/{id}/water-reminder` | 浇水提醒 |
| PUT | `/api/plants/{id}` | 更新植物 |
| POST | `/api/plants/{id}/status` | 设置植物状态 |
| DELETE | `/api/plants/{id}` | 删除植物（级联删除记录） |
| POST | `/api/waterings` | 记录浇水 |
| GET | `/api/waterings` | 分页查询浇水记录（`plant_id`） |
| DELETE | `/api/waterings/{id}` | 删除浇水记录 |
| POST | `/api/fertilizings` | 记录施肥 |
| GET | `/api/fertilizings` | 分页查询施肥记录（`plant_id`/`fertilizer_type`） |
| DELETE | `/api/fertilizings/{id}` | 删除施肥记录 |
| POST | `/api/pests` | 记录病虫害 |
| GET | `/api/pests` | 分页查询病虫害（`plant_id`/`severity`/`status`） |
| GET | `/api/pests/{id}` | 获取病虫害详情 |
| POST | `/api/pests/{id}/resolve` | 标记病虫害已处理 |
| DELETE | `/api/pests/{id}` | 删除病虫害记录 |

统一响应结构：`{"code":0,"message":"ok","data":...}`。

## 测试

```bash
go test ./...
```
