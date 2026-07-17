# go-proxy

基于 HTTP `Host` 头的轻量反向代理：监听本地 `8080`，将请求转发到 `Host` 指定的真实上游地址。

## 功能

- 监听 `:8080` 提供反向代理
- 监听 `:8181` 提供健康检查
- 按请求 `Host` 头路由到真实上游（HTTP）
- 支持全部标准 HTTP Method（GET / POST / PUT / PATCH / DELETE / HEAD / OPTIONS 等）
- 请求/响应超时限制：10 秒

## 要求

- Go 1.24+

## 快速开始

```bash
# 启动代理
go run .

# 或先编译再运行
go build -o go-proxy .
./go-proxy
```

启动后日志示例：

```text
health listening on :8181
proxy listening on :8080
```

## 健康检查

独立监听 `8181`，返回 `200` 与正文 `ready`：

```bash
curl http://127.0.0.1:8181/actuator/health/liveness
curl http://127.0.0.1:8181/actuator/health/readiness
```

## 使用示例

通过设置 `Host` 头访问真实目标：

```bash
# GET
curl -H "Host: httpbin.org" http://127.0.0.1:8080/get

# POST
curl -X POST -H "Host: httpbin.org" \
  -H "Content-Type: application/json" \
  -d '{"hello":"world"}' \
  http://127.0.0.1:8080/post

# 其他 Method
curl -X PUT    -H "Host: example.com" http://127.0.0.1:8080/path
curl -X DELETE -H "Host: example.com" http://127.0.0.1:8080/path
```

说明：`Host` 应为上游主机名（可含端口），例如 `example.com` 或 `127.0.0.1:9000`，不要带 `http://`。

## 测试

```bash
go test -v ./...
```

覆盖场景：

- 按 Host 正确转发请求与响应体
- 全 Method 透传
- 上游响应超时被正确截断
- 健康检查接口返回 200 / ready

## 项目结构

```text
go-proxy/
├── main.go         # 服务入口：代理 :8080，健康检查 :8181
├── proxy.go        # 基于 Host 的 ReverseProxy 实现
├── proxy_test.go   # 代理单元测试
├── health.go       # 健康检查接口
├── health_test.go  # 健康检查单元测试
├── go.mod
└── README.md
```
