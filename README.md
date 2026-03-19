# sub-merge

Clash 订阅合并服务。将多个副订阅的节点合并到主订阅中，通过 HTTP API 提供服务。

## 使用方式

### 启动服务

```bash
go run .
# 服务默认监听 :8080
```

访问 `http://localhost:8080/` 可打开 Web 页面，在页面上填写订阅信息后一键生成合并链接。

### 环境变量

| 环境变量 | 说明 | 默认值 |
|---------|------|--------|
| `CACHE_MAIN` | 是否缓存主订阅 | `true`（设为 `false` 关闭） |
| `CACHE_SUB` | 是否缓存副订阅 | `true`（设为 `false` 关闭） |
| `CACHE_TTL` | 缓存过期时间 | `10m`（支持 Go duration 格式如 `5m`、`1h`） |

```bash
CACHE_MAIN=true CACHE_SUB=false CACHE_TTL=15m go run .
```

### API

```
GET /merge?main=<主订阅URL>&sub=<备注名>|<副订阅URL>&ignore_failed=true&ua=clash-verge/v2.0
```

**参数说明：**

| 参数 | 必填 | 说明 |
|------|------|------|
| `main` | 是 | 主订阅 URL |
| `sub` | 否 | 副订阅，格式：`备注名\|URL`，可指定多个 |
| `ignore_failed` | 否 | 副订阅请求失败时是否忽略，默认 `true` |
| `ua` | 否 | 请求订阅时使用的 User-Agent，默认 `clash-verge/v2.0` |

### 示例

```
http://localhost:8080/merge?main=https://example.com/clash&sub=机场B|https://b.com/sub&sub=机场C|https://c.com/sub&ua=clash-meta/v1.0
```

## 合并规则

1. 将副订阅的所有节点加入主订阅的 `proxies` 列表
2. 为每个副订阅创建一个 `select` 类型的分组，名称为备注名，放在 `proxy-groups` 的第二个位置
3. 在主订阅的每一个**原始分组**的 `proxies` 列表中插入副订阅分组名：
   - 若该分组的 `proxies` 中没有引用其他分组 → 插入到**最前面**
   - 若已有其他分组引用 → 插入到**最后一个分组引用之后**
4. 副订阅分组之间互不引用

## 其他

- 订阅内容如果是 base64 编码的 Clash YAML 配置，会自动解码处理
- 主订阅请求失败时直接返回错误；副订阅失败行为由 `ignore_failed` 参数控制
