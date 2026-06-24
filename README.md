# campus-market-ddd

校园二手交易平台的后端服务，Go 写的，分层架构，带了个 AI 助手。

写这个东西主要是因为 MVC 版的 controller 越来越胖，趁着还没变成屎山就重构了一版，顺便把一直想试的分层架构实践了一下。后来看到大模型 API 挺便宜，就接了个通义千问上去，效果还行。

## 能干什么

- 注册登录，JWT 鉴权
- 发布二手商品、搜索、浏览
- 下单、确认收货、取消订单
- 图片上传
- 问 AI（接的通义千问，支持流式输出）
- AI Agent 可以帮你搜商品、算价格

## 跑起来

```bash
# 1. 装依赖
go mod download

# 2. 改配置
cp .env.example .env
# 编辑 .env，填上你的数据库密码和通义千问 API Key
# API Key 去 https://bailian.console.aliyun.com/ 免费领

# 3. 确保 MySQL 和 Redis 在跑

# 4. 启动（会自动建表）
make restart
# 或者直接 go run ./cmd/server/

# 5. 打开 Swagger 文档
# http://localhost:8088/swagger/index.html
```

AI 功能需要填 `DASHSCOPE_API_KEY`，不要的话把 `.env` 里的 key 留空，不影响其他功能。

## 项目结构

```
cmd/server/       入口，Wire 依赖注入
api/v1/           handler 层，处理 HTTP 请求，参数校验
internal/
  application/    usecase 层，编排业务逻辑
  domain/         领域层，实体定义、业务规则、仓储接口
  infrastructure/ 基础设施层，MySQL 实现、Redis 缓存
pkg/              通用工具，config、jwt、logger、middleware
configs/          配置文件
docs/             Swagger 文档
deployments/      Dockerfile
```

没有严格按照 DDD 那套来（太啰嗦），但核心思想是一样的——业务逻辑不依赖数据库，改仓储实现不用动业务代码。

## 用到的轮子

| 类别 | 东西 |
|------|------|
| Web 框架 | Gin |
| ORM | GORM |
| 数据库 | MySQL |
| 缓存 | Redis |
| 鉴权 | JWT（golang-jwt） |
| 依赖注入 | Wire（编译期生成代码，不拖启动速度） |
| 日志 | Zap |
| 配置 | Viper |
| API 文档 | Swagger（swaggo） |
| 大模型 | 通义千问 / DeepSeek（改配置切换） |
| 容器 | Docker |

## API 大概长这样

```
POST   /api/v1/register          注册
POST   /api/v1/login             登录
GET    /api/v1/goods              商品列表
GET    /api/v1/goods/search?q=   搜索商品
GET    /api/v1/goods/:id          商品详情
POST   /api/v1/goods              发布商品（需登录）
PUT    /api/v1/goods/:id          修改商品
DELETE /api/v1/goods/:id          删除商品
POST   /api/v1/orders             下单
GET    /api/v1/orders             我的订单
PUT    /api/v1/orders/:id/confirm 确认收货
PUT    /api/v1/orders/:id/cancel  取消订单
POST   /api/v1/ai/chat            AI 对话（流式 SSE）
POST   /api/v1/ai/agent           AI Agent
```

详细接口文档启动后看 Swagger 页面。

## 设计上的一些选择

**为什么分层？** MVC版的 controller 一个文件几百行，加个功能要翻半天。分层之后每个文件都很短，改业务逻辑不动 handler，换数据库实现不动业务代码。目前就三个实体，看起来可能有点过度设计，但后面加东西会很舒服。

**为什么用 Wire？** 编译期的依赖注入，生成的就是普通 Go 代码，不拖启动速度。最大的好处是依赖关系在 `wire.go` 里一目了然，不像运行时注入那样到处找谁依赖谁。

**Redis 怎么用的？** 目前就缓存了商品列表，Token Bucket 做限流。后面订单热点数据也可以扔进去，还没做。

**AI 怎么接的？** 抽象了一个 LLMClient 接口，切换模型改配置就行，不用动代码。Agent 模式就是让大模型自己判断要不要调工具函数——比如用户说"帮我找一下有没有二手iPhone"，Agent 会自动调商品搜索的 tool。

## TODO

- [ ] 加单元测试，目前只有一个骨架
- [ ] 商品图片存 OSS，现在存本地
- [ ] 消息队列处理下单（防超卖）
- [ ] 加个简单的前端页面，纯 API 不太好看

## License

MIT
