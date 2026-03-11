# Draft: Consul Service Registry Wrapper

## Requirements (confirmed)
- **注册中心**: Consul
- **健康监测**: 每5秒一次，配置TTL
- **服务注册**: 使用Consul自带API完成
- **优雅退出**: 必须实现优雅退出
- **go get兼容**: 推送到git仓库后可通过`go get`调用（独立可复用库）
- **服务类型**: gRPC服务
- **配置方式**: 配置文件（与现有Nacos配置类似）
- **服务发现**: 完整服务网格（注册+发现+负载均衡+健康检查）

## Technical Decisions
- **模块名**: `github.com/yuhang-jieke/opencodeai`
- **已存在依赖**: Consul API v1.15.0已安装
- **语言版本**: Go 1.25.1

## Research Findings
- **Consul API**: hashicorp/consul/api v1.15.0已安装
- **TTL模式**: 5秒TTL，心跳间隔2.5秒（TTL/2）
- **优雅退出顺序**: Signal → SetNotReady → Wait → Deregister → Stop Reporter → HTTP Shutdown
- **模块结构**: 单一公共包 + internal/私有代码
- **线程安全**: sync.RWMutex用于Registry，sync.Mutex用于HealthReporter

## Technical Decisions
- **模块名**: `github.com/yuhang-jieke/opencodeai/registry` (独立子包)
- **已存在依赖**: Consul API v1.15.0已安装
- **语言版本**: Go 1.25.1
- **API风格**: 简单API（如 registry.Register(service)）
- **健康检查**: TTL心跳检查（5秒间隔）
- **服务发现**: 完整服务网格（注册+发现+负载均衡）

## Open Questions
1. ~~这是独立的库还是集成到现有服务中？~~ → 独立子包
2. ~~需要支持哪些服务注册场景（gRPC、HTTP、自定义）？~~ → gRPC服务
3. ~~配置方式：代码配置、配置文件、环境变量？~~ → 配置文件
4. ~~是否需要服务发现功能（除了注册）？~~ → 完整服务网格
5. ~~Consul服务器部署情况？~~ → 已有Consul服务器
6. ~~多实例负载均衡？~~ → 需要支持
7. ~~API风格？~~ → 简单API
8. ~~健康检查方式？~~ → TTL心跳检查
9. ~~项目结构？~~ → 子包结构
10. ~~示例代码？~~ → 需要
11. ~~配置示例？~~ → 需要
12. ~~文档？~~ → 完整文档

**测试策略**: 待确认

## Scope Boundaries
- INCLUDE: Consul客户端初始化、服务注册、TTL健康检查、优雅退出
- EXCLUDE: (待确认)