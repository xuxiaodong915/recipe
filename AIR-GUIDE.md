# air 使用指南

> **air** 是一个 Go 代码热重载工具。改代码保存后自动编译重启，不用手动 `go run`。

---

## 一、前提条件

首先确认 air 已安装：

```bash
go version           # 确认 Go 已装
air -v               # 确认 air 已装，显示版本号即正常
```

如果没装：

```bash
go install github.com/air-verse/air@latest
```

---

## 二、启动（一条命令）

在 `wechat-server` 目录下打开 **Git Bash** 终端，执行：

```bash
cd /e/GO/recipe/wechat-server
DB_PORT=3307 air
```

> `DB_PORT=3307` 指定 MySQL 端口。Docker 的 MySQL 用了 3307 端口，不设这个会连不上。

### 成功启动后会看到：

```
  __    _   ___
 / /\  | | | |_)
/_/--\ |_| |_| \_  v1.65.3

watching .
watching config
watching database
watching handlers
watching models
watching seed
building...
running...
```

---

## 三、日常使用

### 启动后做什么？

**改代码 → Ctrl+S 保存 → air 自动重编译重启 → 刷新小程序看效果**

无需任何额外操作。终端里会显示每次的重编译日志：

```
main.go has changed
building...
running...
```

### 停止

在 air 运行的终端按 **`Ctrl + C`** 即可。

---

## 四、配置文件说明

配置文件是 `wechat-server/.air.toml`，核心配置项：

| 配置 | 值 | 含义 |
|------|-----|------|
| `root` | `.` | 监听当前目录 |
| `cmd` | `go build -o ./tmp/main .` | 编译命令 |
| `include_ext` | `go, tpl, tmpl, html` | 哪些类型的文件改动会触发重编译 |
| `exclude_dir` | `tmp, uploads, images, cmd, ...` | 这些目录下的文件改动不理睬 |
| `exclude_file` | `server.log` | 日志文件改动不理睬 |
| `delay` | `1000`（1秒） | 检测到改动后等多久开始编译（防抖动） |

### 为什么排除这些目录？

- `uploads/` — 用户上传的图片，跟代码无关
- `images/` — 种子图片，跟代码无关
- `server.log` — 日志文件频繁写入，不触发编译
- `tmp/` — air 自己编译出的临时文件
- `cmd/` — 临时测试脚本，不是主程序

---

## 五、常见问题

### Q1: 启动报 `bind: address already in use`

说明 8080 端口已被占用（可能之前开的服务没关）。

```bash
# 查看谁在占用
netstat -ano | grep ":8080" | grep LISTENING

# 杀掉它（把 PID 换成实际数字）
taskkill //F //PID 12345
```

### Q2: 启动报 `connectex: No connection could be made`

MySQL 连不上。检查两件事：

1. Docker MySQL 是否在运行：
   ```bash
   docker ps | grep mysql
   ```

2. `DB_PORT` 是否设对了。Docker MySQL 用 3307，本地 `go run` 默认走 3306，必须加 `DB_PORT=3307`

### Q3: air 启动了但接口报 500 错误

看 `wechat-server/server.log`，里面有完整的 GORM SQL 日志和错误：

```bash
tail -20 /e/GO/recipe/wechat-server/server.log
```

### Q4: 不想记 `DB_PORT=3307` 这个前缀

写进 `.bashrc`，一劳永逸：

```bash
echo 'export DB_PORT=3307' >> ~/.bashrc
source ~/.bashrc
```
### Q5: 8080 端口被占用了

先杀掉进程：

```bash
netstat -ano | grep ":8080" | grep LISTENING
```
拿到 PID 后：
```bash
taskkill //F //PID 显示的PID数字
```
然后重新执行
```bash
DB_PORT=3307 air
```

之后直接用 `air` 就行了。

### Q5: 改了 `.air.toml` 要重启 air 吗？

要，配置文件改动不会被热重载，需要 `Ctrl+C` 后重新 `air`。

---

## 六、和 Docker 部署的关系

| 场景 | MySQL 端口 | 后端端口 | 启动命令 |
|------|-----------|---------|---------|
| 本地 air 开发 | 3307 (Docker MySQL) | 8080 | `DB_PORT=3307 air` |
| Docker 部署 | 3306 (容器内) | 8088 | `docker compose up -d` |

两者可以同时跑，互不冲突。App 端改 `app.js` 里的 `baseUrl` 端口即可切。
