# FarmCtl 智慧农业大棚环境控制平台

FarmCtl 面向智慧农业大棚生产管理场景，覆盖园区命名空间、大棚注册与状态、
环境采集与控制规则、灌溉与卷帘设备执行、水肥作业通知与确认、采收批次入库、
传感器容量配额、环境统计窗口与审计留痕，所有数据以 JSON 文件持久化在本地
数据目录，无外部数据库依赖。

## 构建

```sh
go build ./...
```

## 运行

```sh
go run ./cmd/farmctl -addr :8080 -data ./data -seed
```

首次运行加 `-seed` 会在空数据目录中写入演示园区、大棚、设备、配额、规则与
批次数据。服务启动后访问：

- 总览首页 http://localhost:8080/
- 大棚控制台 http://localhost:8080/greenhouses
- 环境控制台 http://localhost:8080/climate
- 采收控制台 http://localhost:8080/harvest
- 审计控制台 http://localhost:8080/audit

## API

服务同时暴露 `/api/*` JSON 接口，包括大棚注册与状态、环境读数采集与上传、
控制规则发布与判定、水肥作业与重试、采收批次与库存、配额、统计窗口与审计
流水等资源。

## 测试与静态检查

```sh
go test ./...
go vet ./...
```
