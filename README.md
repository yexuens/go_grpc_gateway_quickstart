# 🚀 Go Fx / gRPC-Gateway 快速开始模板

这是一个现代 Go 微服务模板，用于展示如何高效地将 **gRPC (HTTP/2)** 服务通过 **gRPC-Gateway (HTTP/1.1/JSON)** 暴露为标准的 RESTful API，并使用 **Uber Fx** 框架进行结构化管理。

## 🌟 项目特性

* **模块化架构：** 使用 **Uber Fx** 进行依赖注入 (DI) 和生命周期管理，确保代码清晰和可扩展性。
* **性能优化：** 在应用启动时**预热 gRPC-Gateway 连接**，解决了常见的首次请求延迟（冷启动）问题。
* **API 文档：** 自动生成 **OpenAPI (Swagger) JSON** 文档，并通过 **Scalar UI** 提供美观、交互式的接口文档页面。
* **Protobuf 最佳实践：** 演示了 `enum`、`timestamp` 和 `metadata`（HTTP Header 转发）的使用。

---

## 🛠️ 技术栈

| 类别 | 技术 | 用途 |
| :--- | :--- | :--- |
| **语言/框架** | Go (Golang) | 主要编程语言 |
| **架构** | Uber Fx | 依赖注入和应用生命周期管理 |
| **API/通信** | gRPC | 服务间高性能通信协议 (HTTP/2) |
| **API 网关** | gRPC-Gateway | 将 gRPC 转换为 RESTful HTTP/JSON |
| **序列化** | Protocol Buffers (Protobuf) | 接口定义和高效数据传输 |
| **文档** | protoc-gen-openapiv2 | 自动生成 Swagger JSON |
| **文档 UI** | Scalar UI | 交互式 API 文档展示 |

---

## 📂 目录结构

项目采用清晰的分层结构，遵循 Go 社区的最佳实践。