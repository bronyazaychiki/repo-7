# 税务资料包复核状态流转 API

## 项目概述

这是一个税务申报资料包准备与口径复核运营的领域规则 API 服务，提供申报资料包、发票汇总、纳税期间、口径说明、差异清单等核心实体的 REST API，重点处理附件缺失、期间错配、口径不一致等业务场景。

## 技术栈

- Go 1.21+
- Echo Web Framework
- PostgreSQL 15+
- GORM ORM

## 核心数据实体

| 实体 | 说明 | 核心字段 |
|------|------|----------|
| DeclarationPackage | 申报资料包 | 编号、名称、状态、负责人、申报期 |
| InvoiceSummary | 发票汇总 | 编号、名称、状态、销项汇总、进项汇总 |
| TaxPeriod | 纳税期间 | 编号、名称、状态、期间范围、资源锁定 |
| CaliberDescription | 口径说明 | 编号、名称、口径内容、匹配规则 |
| DifferenceList | 差异清单 | 编号、差异类型、差异值、关闭类型 |
| AttachmentMaterial | 附件材料 | 编号、状态、缺失时长、文件路径 |
| SubmissionRecord | 提交记录 | 编号、状态、销项汇总、提交时间 |
| ProcessRecord | 处理记录 | 编号、状态、进项清单、处理结果 |
| ExceptionEvent | 异常事件 | 编号、事件类型、优先级、风险等级 |

## 核心API模块

### 基础REST API
- `/api/v1/declaration-packages` - 申报资料包 CRUD
- `/api/v1/invoice-summaries` - 发票汇总 CRUD
- `/api/v1/tax-periods` - 纳税期间 CRUD

### 状态流转API
- `/api/v1/declaration-packages/:id/status` - 状态流转（限制非法跳转）
- `/api/v1/attachment-materials/:id/upload` - 标记已上传
- `/api/v1/attachment-materials/:id/verify` - 标记已验证
- `/api/v1/exception-events/:id/handle` - 开始处理异常
- `/api/v1/exception-events/:id/resolve` - 解决异常
- `/api/v1/exception-events/:id/close` - 关闭异常

### 批量导入API
- `/api/v1/caliber-descriptions/batch-import` - 口径批量导入（返回逐行校验结果）

### 异常判定API
- `/api/v1/attachment-materials/check-missing` - 附件缺失异常判定（生成风险等级）

### 计算API
- `/api/v1/completeness/calculate` - 资料完整率计算（输出明细分、总分、解释）
- `/api/v1/completeness/batch-recalculate` - 批量重算完整率

### 追溯API
- `/api/v1/difference-lists/trace` - 差异清单追溯（按批次、时间、状态）
- `/api/v1/declaration-packages/:id/history` - 操作历史查询

### 统计聚合API
- `/api/v1/statistics/summary` - 统计摘要
- `/api/v1/statistics/by-role/:role` - 按角色统计
- `/api/v1/statistics/by-type/:type` - 按异常类型统计
- `/api/v1/difference-lists/close-rate` - 差异关闭率分析

### 其他API
- `/api/v1/health` - 健康检查
- `/api/v1/archive/snapshot` - 归档快照
- `/api/v1/tax-periods/check-conflict` - 资源冲突检查

## 领域业务规则

### 规则1：附件缺失阈值规则
当附件缺失出现且持续超过配置阈值（默认48小时）时，系统必须生成高优先级异常，并禁止直接归档。

### 规则2：资料完整率计算规则
资料完整率根据申报资料包状态（30%）、发票汇总完整性（25%）、收集申报附件准时情况（25%）和异常次数（20%）加权计算。

### 规则3：口径核对状态规则
核对期间口径完成前不能进入最终关闭状态，若存在期间错配必须先生成复核任务。

### 规则4：纳税期间资源占用规则
同一纳税期间在同一时间窗口内不能重复占用关键资源，冲突时给出替代建议。

### 规则5：差异关闭率统计规则
统计页必须能解释差异关闭率变化来源，拆分为正常、异常、超时和人工调整四类。

## 安装与运行

### 1. 启动PostgreSQL数据库

等待数据库启动完成（约10秒）。

### 2. 安装Go依赖

```bash
go mod tidy
```

### 3. 初始化数据库并导入Seed数据

```bash
# 运行应用并自动迁移数据库
go run src/main/main.go seed
```

### 4. 启动服务

```bash
go run src/main/main.go
```

服务将在 `http://localhost:8080` 启动。

### 5. 重置数据库

```bash
go run src/main/main.go reset
```

## API测试

### 使用HTTP示例脚本

```bash
chmod +x scripts/http_examples.sh
./scripts/http_examples.sh
```

### 使用curl测试

```bash
# 健康检查
curl http://localhost:8080/api/v1/health

# 创建申报资料包
curl -X POST http://localhost:8080/api/v1/declaration-packages \
  -H "Content-Type: application/json" \
  -d '{"code":"PKG-001","name":"测试资料包","owner":"张三","period":"2024-Q1"}'

# 状态流转
curl -X POST http://localhost:8080/api/v1/declaration-packages/1/status \
  -H "Content-Type: application/json" \
  -d '{"to_status":"collecting","operator":"张三"}'

# 计算完整率
curl -X POST http://localhost:8080/api/v1/completeness/calculate \
  -H "Content-Type: application/json" \
  -d '{"package_id":1}'

# 检查附件缺失异常
curl -X POST http://localhost:8080/api/v1/attachment-materials/check-missing \
  -H "Content-Type: application/json" \
  -d '{"threshold_hours":48}'
```

### 运行Go测试

```bash
go test ./tests/...
```

## Seed数据说明

项目包含40+条Seed数据，覆盖：
- 8个申报资料包（不同状态）
- 6个发票汇总（不同状态）
- 5个纳税期间（包含资源锁定）
- 6个口径说明（不同状态）
- 6个差异清单（不同关闭类型）
- 8个附件材料（包含缺失状态）
- 6个提交记录（不同状态）
- 6个处理记录（不同状态）
- 8个异常事件（不同类型和优先级）
- 10条操作历史记录

## 状态流转说明

### 申报资料包状态流转
```
draft -> collecting -> reviewing -> caliber_check -> pending -> closed -> archived
```

### 附件材料状态流转
```
pending -> uploaded -> verified -> missing -> exception
```

### 异常事件状态流转
```
open -> handling -> resolved -> closed
```

## 配置说明

环境变量配置：
- `SERVER_PORT`: 服务端口（默认8080）
- `SERVER_HOST`: 服务主机（默认0.0.0.0）
- `DB_HOST`: 数据库主机（默认localhost）
- `DB_PORT`: 数据库端口（默认5432）
- `DB_USER`: 数据库用户（默认postgres）
- `DB_PASSWORD`: 数据库密码（默认postgres）
- `DB_NAME`: 数据库名称（默认tax_review）

通过API可以：
1. 创建数据（申报资料包、发票汇总等）
2. 触发领域计算（完整率计算、异常判定）
3. 查看异常解释（风险等级、风险说明）
4. 重算统计（批量重算完整率）
5. 查询追溯链（差异清单追溯、操作历史）

项目包含30+个代码文件：
- 配置与数据库：3个
- 数据模型：1个（包含9个实体）
- DTO：1个
- Repository：10个
- Service：9个
- Handler：9个
- Router：1个
- Main：1个
- Seed：1个
- Tests：2个
- Scripts：1个
