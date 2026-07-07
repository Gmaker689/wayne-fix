# Wayne 本地部署修复记录

## 问题 1：MySQL 未就绪导致 backend 不断 panic 重启

**现象**：`wayne-backend` 启动时 MySQL 还在初始化（install_db → 临时启动 → 关闭 → 正式启动），backend 连不上数据库直接 panic，不断重启直到 MySQL 就绪。

**修改文件**：

### [hack/docker-compose/docker-compose.yaml](hack/docker-compose/docker-compose.yaml)

1. MySQL 服务添加 healthcheck：
```yaml
healthcheck:
  test: ["CMD", "mysqladmin", "ping", "-h", "localhost"]
  interval: 2s
  timeout: 10s
  retries: 30
```

2. backend 的 depends_on 改为等待 MySQL 健康检查通过：
```yaml
depends_on:
  mysql:
    condition: service_healthy
```

### [src/backend/initial/db.go](src/backend/initial/db.go)

`ensureDatabase()` 函数增加重试逻辑：启动时如果 MySQL 未就绪，每 2 秒重试一次，最多 30 次。收到 1049 错误码（Unknown database）说明 MySQL 已就绪，走正常建库流程。

---

## 问题 2：config.js 使用占位符 IP

**现象**：`config.js` 中 `URL: 'http://yourip:8080'`，本地运行时 `yourip` 无法解析。

**修改文件**：[hack/docker-compose/conf/config.js](hack/docker-compose/conf/config.js)

```js
URL: 'http://localhost:8080'  // 原为 'http://yourip:8080'
```

---

## 问题 3：登录请求 body 为空导致 400 错误

**现象**：登录时 `POST /login/db?username=admin&password=admin` 的 `content-length: 0`，后端报 `unexpected end of JSON input`。

**根因**：登录按钮 `type="submit"` 在 `<form>` 内，点击后 Angular HTTP 请求和浏览器原生表单提交同时触发，原生提交导致页面跳转，Angular 请求被中断，body 未发出。

### [src/frontend/src/app/shared/auth-module/sign-in/sign-in.component.html](src/frontend/src/app/shared/auth-module/sign-in/sign-in.component.html)

两个按钮 `type="submit"` → `type="button"`，阻止原生表单提交：

```html
<!-- 立即登录按钮 -->
<button type="button" (click)="onSubmit()">立即登录</button>
<!-- OAuth2 登录按钮 -->
<button type="button" (click)="oauth2Login()">{{getOAuth2Title()}}</button>
```

### [src/backend/controllers/auth/authenticator.go](src/backend/controllers/auth/authenticator.go)

1. 仅当请求 body 非空时才解析 JSON（兼容 GET/OAuth2 回调等无 body 请求）
2. body 为空时回退从 URL query params 读取 username/password：

```go
var postData LoginData
body := c.Ctx.Input.RequestBody
if len(body) > 0 {
    err := json.Unmarshal(body, &postData)
    // ...
}
// body 为空时从 URL query params 读取
if postData.UserName == "" && postData.Password == "" {
    postData.UserName = c.Ctx.Input.Query("username")
    postData.Password = c.Ctx.Input.Query("password")
}
```

---

## 问题 4：Docker 镜像构建失败

**现象**：`docker build` 报 `goproxy.io` 返回 404，所有 Go 依赖包下载失败；`plugins` 包缺失。

### [Dockerfile](Dockerfile)

Go 代理切换：

```dockerfile
export GOPROXY=https://goproxy.cn   # 原为 https://goproxy.io
```

### [src/backend/plugins/plugins.go](src/backend/plugins/plugins.go)（新建）

`router.go` 和 `syncdb.go` 中空白导入了 `github.com/Qihoo360/wayne/src/backend/plugins`，但对应目录不存在。新建最小包使编译通过：

```go
package plugins
```

---

## 本地重新构建 & 运行

```bash
# 1. 构建 backend 镜像
docker build --no-cache -t 360cloud/wayne-backend:latest .

# 2. 重启服务
cd hack/docker-compose
docker-compose down
docker-compose up -d

# 3. 浏览器访问
open http://127.0.0.1:4200
```
