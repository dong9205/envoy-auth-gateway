# Envoy Backends

一个基于 Go 语言的多服务后端系统，提供 Legacy Token 认证、JWT 认证和区域后端服务，专为与 Envoy 代理集成而设计。

## 📋 目录

- [功能特性](#功能特性)
- [系统架构](#系统架构)
- [技术栈](#技术栈)
- [项目结构](#项目结构)
- [安装和构建](#安装和构建)
- [使用方法](#使用方法)
- [API 文档](#api-文档)
- [测试命令](#测试命令)
- [Envoy 集成](#envoy-集成)
- [开发说明](#开发说明)

## ✨ 功能特性

### Service A (Legacy Auth Service)
- **Legacy Token 认证**: 提供非 JWT 的 Token 认证机制
- **Envoy 授权接口**: 实现 `ext_authz` 协议，支持 Envoy 外部授权
- **Token 管理**: 在内存中维护 Token 到用户信息的映射关系
- **区域路由支持**: 通过响应头设置 `x-region` 和 `x-company`，支持 Envoy 路由

### JWT Service
- **JWT Token 生成**: 使用 `golang-jwt/jwt` 库生成标准 JWT Token
- **Claims 支持**: Token 中包含 `company` 和 `region` 字段
- **Token 验证**: 提供 JWT Token 验证功能

### Regional Backends
- **区域后端模拟**: 可配置的区域后端服务
- **灵活部署**: 支持通过命令行参数指定端口和区域名称

## 🏗 系统架构

```mermaid
graph TB
    Client[客户端] -->|HTTP请求<br/>:8080| Envoy[Envoy Proxy<br/>API Gateway<br/>:8080]
    
    Envoy -->|Lua脚本解析| Lua[Lua Filter<br/>Token解析]
    
    Lua -->|JWT Token| JWTParse{解析JWT<br/>提取region}
    Lua -->|Legacy Token| ServiceA[Service A<br/>Legacy Auth Service<br/>:5000]
    
    ServiceA -->|返回x-region| Envoy
    JWTParse -->|提取region| Envoy
    
    Envoy -->|根据x-region路由| Router{路由决策}
    
    Router -->|x-region=cn| CNBackend[CN Backend<br/>:8081]
    Router -->|x-region=us| USBackend[US Backend<br/>:9081]
    Router -->|默认/无region| DefaultBackend[Default Backend<br/>:7081]
    
    Client -.->|获取Token| JWTService[JWT Service<br/>:5001]
    Client -.->|获取Token| ServiceA
    
    style Envoy fill:#e1f5ff
    style ServiceA fill:#fff4e1
    style JWTService fill:#fff4e1
    style CNBackend fill:#e8f5e9
    style USBackend fill:#e8f5e9
    style DefaultBackend fill:#e8f5e9
    style Lua fill:#f3e5f5
```

### 架构说明

1. **客户端请求流程**:
   - 客户端向 Envoy Proxy (端口 8080) 发送 HTTP 请求
   - 请求可携带 `Authorization` 头（JWT Bearer Token 或 Legacy Token）

2. **Token 解析与认证**:
   - Envoy 使用 Lua Filter 解析请求中的 Token
   - **JWT Token**: Lua 脚本直接解析 JWT payload，提取 `region` 字段
   - **Legacy Token**: 如果无法解析 JWT，则调用 Service A (端口 5000) 的 `/auth` 接口进行验证
   - Service A 验证 Token 后返回 `x-region` 和 `x-company` 响应头

3. **区域路由**:
   - Envoy 根据 `x-region` Header 进行路由决策
   - `x-region=cn` → 路由到 CN Backend (端口 8081)
   - `x-region=us` → 路由到 US Backend (端口 9081)
   - 默认或无 region → 路由到 Default Backend (端口 7081)

4. **Token 获取**:
   - 客户端可通过 JWT Service (端口 5001) 获取 JWT Token
   - 客户端可通过 Service A (端口 5000) 获取 Legacy Token

## 🛠 技术栈

- **语言**: Go 1.25+
- **Web 框架**: [gin-gonic/gin](https://github.com/gin-gonic/gin)
- **命令行框架**: [spf13/cobra](https://github.com/spf13/cobra)
- **JWT 库**: [golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt)

## 📁 项目结构

```
envoy-backends/
├── main.go                    # 主程序入口
├── go.mod                     # Go 模块定义
├── go.sum                     # 依赖校验文件
├── README.md                  # 项目文档
├── envoy.yaml                 # Envoy 配置文件
├── cmd/                       # Cobra 命令定义
│   ├── root.go               # 根命令
│   ├── service_a.go          # Service A 命令
│   ├── jwt_service.go        # JWT Service 命令
│   └── regional_backend.go   # Regional Backend 命令
└── services/                  # 服务实现
    ├── servicea/
    │   └── service.go        # Legacy Auth Service 实现
    ├── jwtservice/
    │   └── service.go        # JWT Auth Service 实现
    └── regional/
        └── service.go        # Regional Backend 实现
```

## 🚀 安装和构建

### 前置要求

- Go 1.25 或更高版本
- Git（用于下载依赖）

### 构建步骤

1. **克隆或进入项目目录**
```bash
cd /opt/custom-gateway
```

2. **下载依赖**
```bash
go mod download
```

3. **构建可执行文件**
```bash
go build -o envoy-backends .
```

4. **验证构建**
```bash
./envoy-backends --help
```

## 📖 使用方法

### 启动 Service A (Legacy Auth Service)

```bash
# 使用默认端口 5000
./envoy-backends service-a

# 指定端口
./envoy-backends service-a -p 5000
```

### 启动 JWT Service

```bash
# 使用默认端口 5001
./envoy-backends jwt-service

# 指定端口
./envoy-backends jwt-service -p 5001
```

### 启动 Regional Backend

```bash
# 使用默认端口 8080 和区域名称 "default"
./envoy-backends regional-backend

# 指定端口和区域
./envoy-backends regional-backend -p 7081 -r default
./envoy-backends regional-backend -p 8081 -r cn
./envoy-backends regional-backend -p 9082 -r us
```

### 查看帮助信息

```bash
# 查看主命令帮助
./envoy-backends --help

# 查看子命令帮助
./envoy-backends service-a --help
./envoy-backends jwt-service --help
./envoy-backends regional-backend --help
```

## 完整测试流程

### 启动服务

```shell
go build  -o envoy-backends  .
./envoy-backends service-a -p 5000
./envoy-backends jwt-service -p 5001
./envoy-backends regional-backend -p 7081 -r default
./envoy-backends regional-backend -p 8081 -r cn
./envoy-backends regional-backend -p 9081 -r us
docker run --rm -it   --name my-envoy   -p 8080:8080   -p 9901:9901   -v $(pwd)/envoy.yaml:/etc/envoy/envoy.yaml   --add-host=host.docker.internal:host-gateway   envoyproxy/envoy:v1.36-latest   envoy -c /etc/envoy/envoy.yaml -l debug
```

### 测试自定义Token
#### Default
```shell
curl http://localhost:8080/api/info
{"message":"Welcome to default backend","region":"default"}
```
#### CN
```shell
curl -X POST "http://localhost:5000/login" -H "Content-Type: application/json" -d '{"username":"user_cn"}'
{"company":"example-company","region":"cn","token":"a41809207d670260b76b0194c4f77e57"}
curl -H "Authorization: a41809207d670260b76b0194c4f77e57" http://localhost:8080/api/info
{"message":"Welcome to cn backend","region":"cn"}
```
#### US
```shell
curl -X POST "http://localhost:5000/login" -H "Content-Type: application/json" -d '{"username":"userus"}'
{"company":"example-company","region":"us","token":"700ef0739a90b0d4cf34826137194412"}
curl -H "Authorization: 700ef0739a90b0d4cf34826137194412" http://localhost:8080/api/info
{"message":"Welcome to us backend","region":"us"}
```
### 测试JWT Token

#### CN
```shell
curl -s -X POST http://localhost:5001/login -H "Content-Type: application/json" -d '{"username": "user_cn", "password": "pass"}'
{"company":"example-company","region":"cn","token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJjb21wYW55IjoiZXhhbXBsZS1jb21wYW55IiwicmVnaW9uIjoiY24iLCJpc3MiOiJodHRwczovL2F1dGguZXhhbXBsZS5jb20iLCJhdWQiOlsibXktc2VydmljZSJdLCJleHAiOjE3NjcwMTI0NjksIm5iZiI6MTc2NjkyNjA2OSwiaWF0IjoxNzY2OTI2MDY5fQ.jIyMrN4lS5VZQPFVM1dews0SRVnot0bOoe5sCAaDGKM"}
curl -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJjb21wYW55IjoiZXhhbXBsZS1jb21wYW55IiwicmVnaW9uIjoiY24iLCJpc3MiOiJodHRwczovL2F1dGguZXhhbXBsZS5jb20iLCJhdWQiOlsibXktc2VydmljZSJdLCJleHAiOjE3NjcwMTI0NjksIm5iZiI6MTc2NjkyNjA2OSwiaWF0IjoxNzY2OTI2MDY5fQ.jIyMrN4lS5VZQPFVM1dews0SRVnot0bOoe5sCAaDGKM" http://localhost:8080/api/info
{"message":"Welcome to cn backend","region":"cn"}
```
#### US
```shell
curl -s -X POST http://localhost:5001/login -H "Content-Type: application/json" -d '{"username": "userus", "password": "pass"}'
{"company":"example-company","region":"us","token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJjb21wYW55IjoiZXhhbXBsZS1jb21wYW55IiwicmVnaW9uIjoidXMiLCJpc3MiOiJodHRwczovL2F1dGguZXhhbXBsZS5jb20iLCJhdWQiOlsibXktc2VydmljZSJdLCJleHAiOjE3NjcwMTI1MzAsIm5iZiI6MTc2NjkyNjEzMCwiaWF0IjoxNzY2OTI2MTMwfQ.6yBMx2PLS4kD4Q7Q7fMuNhy51lTJ4cexV_1VnYCNG4s"}
curl   -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJjb21wYW55IjoiZXhhbXBsZS1jb21wYW55IiwicmVnaW9uIjoidXMiLCJpc3MiOiJodHRwczovL2F1dGguZXhhbXBsZS5jb20iLCJhdWQiOlsibXktc2VydmljZSJdLCJleHAiOjE3NjcwMTI1MzAsIm5iZiI6MTc2NjkyNjEzMCwiaWF0IjoxNzY2OTI2MTMwfQ.6yBMx2PLS4kD4Q7Q7fMuNhy51lTJ4cexV_1VnYCNG4s" http://localhost:8080/api/info
{"message":"Welcome to us backend","region":"us"}
```

### 必须经过三方服务确认的Token

参考`envoy-lua+ext_authz.yaml`配置
- **逻辑失败 vs 网络失败**:
  - 如果 Service A 返回 401 Unauthorized 或 403 Forbidden，Envoy 依然会拦截请求并给客户端返回错误，因为它认为这是明确的“拒绝访问”。
  - failure_mode_allow 仅针对 网络错误、连接超时、5xx 错误 起作用。
- 超时时间 (timeout):
  - 建议在 http_service 中设置 timeout（如 0.5s）。如果不设置且 Service A 响应极慢，客户端会一直等待。
## 💻 开发说明

### 代码结构

- **cmd/**: Cobra 命令定义，每个服务对应一个命令文件
- **services/**: 服务实现，每个服务独立目录
- **main.go**: 程序入口，调用 Cobra 执行命令

### 注意事项

- Service A 的 Token 存储在内存中，服务重启后 Token 会失效
- JWT Service 的密钥硬编码在代码中，生产环境应使用环境变量或配置文件
- 区域后端支持多实例部署，通过不同端口和区域名称区分

**注意**: 本项目为演示和测试用途，生产环境使用前请进行安全加固和性能优化。

