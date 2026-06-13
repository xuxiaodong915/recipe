# 🐳 菜谱后端 Docker 打包发布指南

> 本文档面向新手，一步步教你如何将 Go 后端项目打包成 Docker 镜像，并在本地运行。

---

## 一、前置准备（只需做一次）

### 1. 安装 Docker

- **Windows**: 下载 [Docker Desktop for Windows](https://www.docker.com/products/docker-desktop/)
- **macOS**: `brew install --cask docker` 或去官网下载
- **Linux**: `curl -fsSL https://get.docker.com | sh`

安装完成后，在终端里输入 `docker --version`，如果能输出版本号就说明安装成功了。

### 2. 确认项目文件

进入 `wechat-server` 目录，确认这3个文件都存在：

| 文件 | 作用 |
|------|------|
| `Dockerfile` | 告诉 Docker 怎么编译和打包你的后端程序 |
| `docker-compose.yml` | 编排多个容器（后端 + 数据库），一键启动整套服务 |
| `.dockerignore` | 告诉 Docker 哪些文件不用打进镜像里（减小体积） |

---

## 二、三个核心文件解释

### Dockerfile — 用大白话说就是"做菜的步骤"

```dockerfile
# 第1步：用 Go 1.26 的编译环境来编译代码
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 go build -o recipe-server .

# 第2步：把编译好的程序放到一个干净的运行环境里
FROM alpine:3.21
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /app/recipe-server .
RUN mkdir -p uploads
COPY --from=builder /app/images ./images
EXPOSE 80
RUN adduser -D appuser && chown -R appuser:appuser /app
USER appuser
ENV PORT=80
CMD ["./recipe-server"]
```

**关键点**：这里用了"多阶段构建"——先在一个大镜像里编译，再把编译好的二进制文件复制到一个小镜像里运行，最终镜像很小很快。

### docker-compose.yml — "打包套餐"一键启动

```yaml
services:
  # 套餐里的第1个菜：MySQL 数据库
  mysql:
    image: mysql:5.7
    container_name: recipe-mysql
    restart: unless-stopped
    command:
      - --character-set-server=utf8mb4       # 支持中文！
      - --collation-server=utf8mb4_unicode_ci
    environment:
      MYSQL_ROOT_PASSWORD: root              # 数据库密码
      MYSQL_DATABASE: recipes                # 自动创建数据库
    ports:
      - "3307:3306"                          # 把宿主机的3307映射到容器的3306
    volumes:
      - mysql_data:/var/lib/mysql            # 数据存在宿主机上，重启不丢失
    healthcheck:                             # 每10秒检查一次数据库是否就绪
      test: ["CMD", "mysqladmin", "ping", "-h", "localhost"]
      interval: 10s
      timeout: 5s
      retries: 5

  # 套餐里的第2个菜：Go 后端程序
  app:
    build: .                                 # 用当前目录的 Dockerfile 构建
    container_name: recipe-server
    restart: unless-stopped
    ports:
      - "8088:80"                            # 把宿主机的8088映射到容器的80
    environment:
      DB_HOST: mysql                         # 数据库地址就是服务名
      DB_PORT: "3306"
      DB_USER: root
      DB_PASS: root
      DB_NAME: recipes
    depends_on:
      mysql:
        condition: service_healthy           # 等数据库就绪了再启动后端
    volumes:
      - uploads_data:/app/uploads            # 上传的图片持久化

volumes:
  mysql_data:                                # 数据卷：存数据库文件
  uploads_data:                              # 数据卷：存上传图片
```

### .dockerignore — "这些东西不用打包进去"

```
*.exe           # Windows 程序文件
data/*.db       # 本地数据库文件
.git/           # Git 历史
README.md       # 文档
```

---

## 三、构建与启动（正式开始）

打开终端，进入 `wechat-server` 目录：

```bash
cd wechat-server
```

### 第一次启动（或代码有改动时）

```bash
docker compose up --build -d
```

- `--build` — 重新构建镜像（代码有改动时需要）
- `-d` — 后台运行（detach）

### 后续日常启动

```bash
docker compose up -d
```

> 没有 `--build`，直接用已有的镜像启动，速度快。

---

## 四、常用命令速查

### 查看状态

```bash
# 查看容器运行状态
docker compose ps

# 输出示例：
# recipe-mysql    mysql:5.7           Up 5 minutes (healthy)   0.0.0.0:3307->3306/tcp
# recipe-server   wechat-server-app   Up 5 minutes              0.0.0.0:8088->80/tcp
```

### 查看日志

```bash
# 查看后端日志
docker logs recipe-server

# 实时跟踪日志（按 Ctrl+C 退出）
docker logs -f recipe-server

# 查看数据库日志
docker logs recipe-mysql
```

### 重启服务

```bash
# 只想重启后端
docker compose restart app

# 想全部重启
docker compose restart
```

### 停止服务

```bash
# 停止所有容器（数据保留）
docker compose down

# 停止容器并删除数据（⚠️ 数据库会清空！）
docker compose down -v
```

### 更新代码后重新部署

```bash
# 三步走：
docker compose down          # 1. 停掉旧的服务
docker compose up --build -d # 2. 重新构建并启动
docker logs recipe-server    # 3. 看日志确认没问题
```

### 进入容器内部调试

```bash
# 进入后端容器的 shell
docker exec -it recipe-server sh

# 进入数据库容器
docker exec -it recipe-mysql bash
```

---

## 五、验证服务是否正常

启动后，用浏览器或 curl 访问以下地址：

```bash
# 1. 查看所有菜系分类
curl http://localhost:8088/api/categories

# 2. 查看所有菜谱
curl http://localhost:8088/api/recipes

# 3. 查看每日推荐
curl http://localhost:8088/api/recipes/daily
```

如果返回 JSON 数据而不是报错，说明一切正常 ✅

### API 完整列表

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/recipes/daily` | 每日推荐 |
| GET | `/api/recipes` | 菜谱列表 |
| GET | `/api/recipes/:id` | 菜谱详情 |
| GET | `/api/categories` | 分类列表 |
| POST | `/api/favorites` | 添加收藏 |
| DELETE | `/api/favorites/:recipe_id` | 取消收藏 |
| GET | `/api/favorites` | 收藏列表 |
| GET | `/api/shopping-list` | 购物清单 |
| POST | `/api/shopping-list` | 添加采购项 |
| POST | `/api/shopping-list/from-recipe` | 整道菜加入采购 |
| PUT | `/api/shopping-list/:id` | 更新采购项 |
| DELETE | `/api/shopping-list/:id` | 删除采购项 |
| DELETE | `/api/shopping-list/checked/clear` | 清除已勾选 |
| POST | `/api/upload` | 上传图片 |
| GET | `/api/images` | 图片列表 |
| GET | `/uploads/*` | 静态文件访问 |
| GET | `/images/*` | 封面图访问 |

---

## 六、常见问题排查

### 端口冲突

如果启动时报 `port is already allocated`：

```bash
# 查看哪些端口被占用
netstat -ano | findstr "8080 3306"

# 解决方案：修改 docker-compose.yml 中的端口映射
# 把 "8088:80" 改成 "其他端口:80"
```

### 中文乱码

如果日志或 API 返回的中文显示为 `???`，说明 MySQL 字符集没配对。确认 `docker-compose.yml` 中的 `command` 部分包含了：

```yaml
command:
  - --character-set-server=utf8mb4
  - --collation-server=utf8mb4_unicode_ci
```

### App 反复重启

```bash
docker logs recipe-server

# 常见原因：
# 1. 数据库还没就绪 → 等半分钟会自动重试
# 2. 数据库密码不匹配 → 检查环境变量
# 3. 旧的数据库表结构与新代码不兼容 → docker compose down -v 重置
```

### 完全重置

```bash
# 停掉并删除所有东西（数据库、上传文件都会被清空）
docker compose down -v

# 重新开始
docker compose up --build -d
```

---

## 七、部署到服务器

当本地测试没问题后，部署到云服务器的步骤：

```bash
# 1. 在服务器上安装 Docker
# 2. 把项目文件复制到服务器（不包括 tmp/、data/、uploads/、*.exe）
# 3. 在服务器项目目录下执行：
docker compose up --build -d

# 4. 如果有防火墙，需要放行端口（以云 API 端口 80 为例）：
#    需要在服务器的安全组/防火墙中开放 80 端口
```

如果部署到微信云托管，需要把 `Dockerfile` 中的 `EXPOSE` 和 `PORT` 设为 80，`docker-compose.yml` 只在本地开发用，云托管不需要。
