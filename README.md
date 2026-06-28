# 迷你论坛 — go-zero 微服务示例

一个基于 go-zero 的迷你论坛，拆分为 **API 网关 + 4 个 gRPC 微服务**，演示完整的微服务架构。

## 架构

```
前端 :5173 ──→ API 网关 :8888 ──gRPC──→ user-rpc :8881  ──→ MySQL
                              ├──gRPC──→ profile-rpc :8882 ──→ MySQL
                              ├──gRPC──→ post-rpc :8883   ──→ MySQL
                              │           └──gRPC──→ score-rpc :8884 ──→ MySQL
                              └──gRPC──→ score-rpc :8884
```

所有 RPC 服务通过 **etcd** 注册与发现。post-rpc 发帖后调用 score-rpc 加积分，演示微服务间通信。

## 项目结构

```
ZeroExample/
├── app/
│   ├── api/                  # API 网关 (HTTP, :8888)
│   └── rpc/
│       ├── user/             # 用户服务 (gRPC, :8881)
│       ├── profile/          # 个人资料 (gRPC, :8882)
│       ├── post/             # 帖子服务 (gRPC, :8883)
│       └── score/            # 积分服务 (gRPC, :8884)
├── db/                       # SQL 建表脚本
├── frontend/                 # React 前端
├── docker-compose.yml
├── Dockerfile.*              # goctl 生成的镜像构建文件
├── start-infra.sh            # 启动 etcd + MySQL
├── start-services.sh         # 编译并启动微服务
└── stop-infra.sh
```

---

## 真机运行（本地开发）

### 依赖

- Go 1.26+
- Docker（etcd + MySQL）
- Node.js 20+（前端）
- goctl（可选，代码生成用）

### 1. 启动基础设施

```bash
# 启动 etcd + MySQL，自动建表
bash start-infra.sh
```

### 2. 启动后端微服务

```bash
# 编译并后台启动 5 个服务
bash start-services.sh build
```

或手动逐个启动：

```bash
# 终端 1~4：各自启动一个 RPC
cd app/rpc/user && go run user.go -f etc/user.yaml
cd app/rpc/profile && go run profile.go -f etc/profile.yaml
cd app/rpc/post && go run post.go -f etc/post.yaml
cd app/rpc/score && go run score.go -f etc/score.yaml

# 终端 5：启动网关
cd app/api && go run forum.go -f etc/forum-api.yaml
```

### 3. 启动前端

```bash
cd frontend
npm install
npm run dev
```

浏览器打开 `http://localhost:5173`。

### 4. 测试 API

```bash
# 注册
curl -X POST http://localhost:8888/user/register \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"pass123","nickname":"Alice"}'

# 登录
TOKEN=$(curl -s -X POST http://localhost:8888/user/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"pass123"}' | grep -o '"token":"[^"]*"' | cut -d'"' -f4)

# 查积分
curl -s http://localhost:8888/score -H "Authorization: Bearer $TOKEN"

# 发帖
curl -s -X POST http://localhost:8888/post/create \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"title":"Hello","content":"World"}'

# 帖子列表
curl -s "http://localhost:8888/post/list?page=1&size=10" \
  -H "Authorization: Bearer $TOKEN"
```

---

## Docker 容器化运行

### 构建镜像

```bash
docker compose build
```

### 一键启动全部服务

```bash
docker compose up -d
```

查看日志：

```bash
docker compose logs -f
```

### 停止

```bash
docker compose down
# 连数据一起删
docker compose down -v
```

### Docker 网络说明

容器化部署时，各服务通过 Docker 服务名通信（`etcd:2379`、`mysql:3306`），本地开发时使用 `127.0.0.1`。两套配置不同，注意区分。

---

## 代码生成（goctl）

如果修改了 `.proto` 或 `.api` 文件，需要重新生成代码：

```bash
export PATH=$PATH:/home/deadnumb/go/bin

# 重新生成 RPC 服务
cd app/rpc/user && goctl rpc protoc user.proto --go_out=. --go-grpc_out=. --zrpc_out=.

# 重新生成 API 网关
cd app/api && goctl api go -api forum.api -dir . --style gozero

# 从 SQL 重新生成 Model
goctl model mysql ddl -src ./db/user.sql -dir ./app/rpc/user/model --style gozero

# 生成 Dockerfile
goctl docker --go app/rpc/user/user.go --exe user-rpc --port 8881 --version 1.26
```
