# 从零搭建迷你论坛微服务 — 手把手教程

> 基于 go-zero + goctl，完整的微服务架构：**API 网关 + 4 个 gRPC 服务**
>
> 涵盖：etcd 服务发现、gRPC 通信（网关→RPC 以及 RPC→RPC）、JWT 认证、MySQL、Docker

---

## 整体架构

```
前端 (Vue/React)
     │ HTTP (JSON)
     ▼
  API 网关 (app/api, :8888)     ← 唯一的 HTTP 入口，JWT 校验在此
     │
     ├── gRPC ──→ rpc/user (:8881)     ──→ MySQL user 表
     │              Register / Login
     │
     ├── gRPC ──→ rpc/profile (:8882)  ──→ MySQL profile 表
     │              GetProfile / UpdateProfile
     │
     ├── gRPC ──→ rpc/post (:8883)     ──→ MySQL post 表
     │              CreatePost / ListPost
     │                  │
     │                  │ ★ 微服务间 RPC 通信范例
     │                  ▼
     │              rpc/score (:8884)   ──→ MySQL score 表
     │                AddScore / GetScore
     │
     └── gRPC ──→ rpc/score (:8884)    ──→ MySQL score 表
                    GetScore
```

### 各层职责

| 层 | 类型 | 端口 | 职责 | 数据源 |
|----|------|------|------|--------|
| api/gateway | HTTP (rest.Server) | 8888 | 接收前端请求、JWT 校验、调用 RPC **编排** | 无（只做路由和编排） |
| rpc/user | gRPC | 8881 | 注册（bcrypt加密）+ 登录（JWT签发） | MySQL user |
| rpc/profile | gRPC | 8882 | 查/改个人信息 | MySQL profile |
| rpc/post | gRPC | 8883 | 创建帖子、帖子分页列表 | MySQL post |
| rpc/score | gRPC | 8884 | 加积分、查积分 | MySQL score |

### 核心教学点

1. **RPC 定义 → goctl 生成 → 实现逻辑** 的标准流水线
2. **网关编排层** vs **RPC 业务层** 的分离
3. **微服务间通信**：post-rpc 发帖后 gRPC 调用 score-rpc 加 1 分
4. **etcd 服务发现**：所有服务注册到 etcd，互相通过 etcd 发现地址

---

## 一、环境准备

### 1.1 确认 goctl

```bash
export PATH=$PATH:/home/deadnumb/go/bin
goctl --help
```

建议加到 `~/.bashrc`：

```bash
echo 'export PATH=$PATH:/home/deadnumb/go/bin' >> ~/.bashrc
source ~/.bashrc
```

### 1.2 确认 Go 和 Docker

```bash
go version
# 应该输出: go version go1.26.3 linux/amd64

docker ps
# 如果提示 permission denied，修复权限后重开终端
# sudo usermod -aG docker $USER  然后退出 WSL 重新进入
```

### 1.3 创建项目目录结构

```bash
cd /home/deadnumb/GoProject/ZeroExample
mkdir -p forum/db forum/frontend
mkdir -p forum/app/api forum/app/rpc/user forum/app/rpc/profile forum/app/rpc/post forum/app/rpc/score
cd forum
go mod init forum
```

### 1.4 启动基础设施（MySQL + etcd）

创建 `docker-compose.yml`：

```yaml
version: '3.8'

services:
  etcd:
    image: bitnami/etcd:3.5
    container_name: forum-etcd
    restart: unless-stopped
    ports:
      - "2379:2379"
    environment:
      - ALLOW_NONE_AUTHENTICATION=yes
      - ETCD_ADVERTISE_CLIENT_URLS=http://127.0.0.1:2379

  mysql:
    image: mysql:8.0
    container_name: forum-mysql
    restart: unless-stopped
    ports:
      - "3306:3306"
    environment:
      MYSQL_ROOT_PASSWORD: root123
      MYSQL_DATABASE: forum
    volumes:
      - forum-mysql-data:/var/lib/mysql
    command: --character-set-server=utf8mb4 --collation-server=utf8mb4_unicode_ci

volumes:
  forum-mysql-data:
```

```bash
docker compose up -d

# 验证
docker ps
docker exec -it forum-mysql mysql -uroot -proot123 forum -e "SELECT 1 AS test;"
```

#### etcd 验证

```bash
docker exec forum-etcd etcdctl put test "hello"
docker exec forum-etcd etcdctl get test
```

---

## 二、数据库设计

全部 SQL 文件放在 `db/` 目录下。

### 2.1 user.sql — 用户表

`db/user.sql`：

```sql
CREATE TABLE `user` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '用户ID',
  `username` varchar(64) NOT NULL COMMENT '用户名',
  `password` varchar(256) NOT NULL COMMENT '密码（bcrypt 加密）',
  `nickname` varchar(64) NOT NULL DEFAULT '' COMMENT '昵称',
  `email` varchar(128) NOT NULL DEFAULT '' COMMENT '邮箱',
  `avatar` varchar(256) NOT NULL DEFAULT '' COMMENT '头像URL',
  `gender` tinyint NOT NULL DEFAULT '0' COMMENT '性别 0-未知 1-男 2-女',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';
```

### 2.2 profile.sql — 个人资料扩展表

`db/profile.sql`：

```sql
CREATE TABLE `profile` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint NOT NULL,
  `bio` varchar(500) NOT NULL DEFAULT '' COMMENT '个人简介',
  `location` varchar(128) NOT NULL DEFAULT '' COMMENT '所在地',
  `website` varchar(256) NOT NULL DEFAULT '' COMMENT '个人网站',
  `birthday` date DEFAULT NULL,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='个人资料表';
```

### 2.3 post.sql — 帖子表

`db/post.sql`：

```sql
CREATE TABLE `post` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint NOT NULL,
  `title` varchar(200) NOT NULL,
  `content` text,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='帖子表';
```

### 2.4 score.sql — 积分表

`db/score.sql`：

```sql
CREATE TABLE `score` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint NOT NULL,
  `score` int NOT NULL DEFAULT 0,
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='积分表';
```

### 2.5 建表

```bash
cd /home/deadnumb/GoProject/ZeroExample/forum
docker exec -i forum-mysql mysql -uroot -proot123 forum < db/user.sql
docker exec -i forum-mysql mysql -uroot -proot123 forum < db/profile.sql
docker exec -i forum-mysql mysql -uroot -proot123 forum < db/post.sql
docker exec -i forum-mysql mysql -uroot -proot123 forum < db/score.sql

# 验证
docker exec -it forum-mysql mysql -uroot -proot123 forum -e "SHOW TABLES;"
```

### 2.6 用 goctl 生成 Model 代码

```bash
cd /home/deadnumb/GoProject/ZeroExample/forum
export PATH=$PATH:/home/deadnumb/go/bin
go get github.com/zeromicro/go-zero@latest

# 为每个表生成 model（先不加缓存简化）
goctl model mysql ddl -src ./db/user.sql -dir ./app/rpc/user/model --style gozero
goctl model mysql ddl -src ./db/profile.sql -dir ./app/rpc/profile/model --style gozero
goctl model mysql ddl -src ./db/post.sql -dir ./app/rpc/post/model --style gozero
goctl model mysql ddl -src ./db/score.sql -dir ./app/rpc/score/model --style gozero

# 查看生成的文件
ls -R app/rpc/user/model/
# 应该看到: usermodel.go  usermodel_gen.go  vars.go
```

---

## 三、定义 RPC 服务契约（.proto 文件）

每个 RPC 服务需要一个 `.proto` 文件。proto 文件是 **契约先行** 的核心，定义了服务的方法签名和消息格式。

### 3.1 user.proto

`app/rpc/user/user.proto`：

```protobuf
syntax = "proto3";

package user;
option go_package = "./user";

message RegisterReq {
  string username = 1;
  string password = 2;
  string nickname = 3;
  string email    = 4;
}

message RegisterResp {
  int64  id       = 1;
  string username = 2;
  string nickname = 3;
}

message LoginReq {
  string username = 1;
  string password = 2;
}

message LoginResp {
  int64    id       = 1;
  string   username = 2;
  string   nickname = 3;
  string   token    = 4;
}

service User {
  rpc Register(RegisterReq) returns(RegisterResp);
  rpc Login(LoginReq) returns(LoginResp);
}
```

### 3.2 profile.proto

`app/rpc/profile/profile.proto`：

```protobuf
syntax = "proto3";

package profile;
option go_package = "./profile";

message GetProfileReq {
  int64 user_id = 1;
}

message ProfileResp {
  int64  id       = 1;
  int64  user_id  = 2;
  string bio      = 3;
  string location = 4;
  string website  = 5;
  string birthday = 6;
}

message UpdateProfileReq {
  int64  user_id  = 1;
  string bio      = 2;
  string location = 3;
  string website  = 4;
  string birthday = 5;
}

message UpdateProfileResp {
  bool ok = 1;
}

service Profile {
  rpc GetProfile(GetProfileReq) returns(ProfileResp);
  rpc UpdateProfile(UpdateProfileReq) returns(UpdateProfileResp);
}
```

### 3.3 post.proto

`app/rpc/post/post.proto`：

```protobuf
syntax = "proto3";

package post;
option go_package = "./post";

message CreatePostReq {
  int64  user_id = 1;
  string title   = 2;
  string content = 3;
}

message PostResp {
  int64  id        = 1;
  int64  user_id   = 2;
  string title     = 3;
  string content   = 4;
  string created_at = 5;
}

message ListPostReq {
  int64 page = 1;
  int64 size = 2;
}

message ListPostResp {
  int64      total = 1;
  repeated PostResp list = 2;
}

service Post {
  rpc CreatePost(CreatePostReq) returns(PostResp);
  rpc ListPost(ListPostReq) returns(ListPostResp);
}
```

### 3.4 score.proto

`app/rpc/score/score.proto`：

```protobuf
syntax = "proto3";

package score;
option go_package = "./score";

message AddScoreReq {
  int64 user_id = 1;
  int64 score   = 2;
}

message AddScoreResp {
}

message GetScoreReq {
  int64 user_id = 1;
}

message GetScoreResp {
  int64 score = 1;
}

service Score {
  rpc AddScore(AddScoreReq) returns(AddScoreResp);
  rpc GetScore(GetScoreReq) returns(GetScoreResp);
}
```

---

## 四、用 goctl rpc 生成 RPC 服务代码

### 4.1 安装 protoc 和 protoc-gen-go

goctl rpc protoc 需要 protoc 编译器：

```bash
# 检查是否已有 protoc
protoc --version

# 如果没有，安装
sudo apt update && sudo apt install -y protobuf-compiler

# protoc-gen-go 和 protoc-gen-go-grpc 已安装（前面确认过）
ls /home/deadnumb/go/bin/protoc-gen-go*
```

### 4.2 生成 4 个 RPC 服务代码

```bash
cd /home/deadnumb/GoProject/ZeroExample/forum

# user-rpc
cd app/rpc/user
goctl rpc protoc user.proto --go_out=. --go-grpc_out=. --zrpc_out=.
cd ../../..

# profile-rpc
cd app/rpc/profile
goctl rpc protoc profile.proto --go_out=. --go-grpc_out=. --zrpc_out=.
cd ../../..

# post-rpc
cd app/rpc/post
goctl rpc protoc post.proto --go_out=. --go-grpc_out=. --zrpc_out=.
cd ../../..

# score-rpc
cd app/rpc/score
goctl rpc protoc score.proto --go_out=. --go-grpc_out=. --zrpc_out=.
cd ../../..
```

### 4.3 理解生成的目录结构

以 `app/rpc/user/` 为例：

```
app/rpc/user/
├── user.proto                 # 你自己写的契约
├── user.go                    # main 入口（goctl 生成）
├── etc/user.yaml              # 配置（goctl 生成框架，你要改）
│
├── user/                      # 由 protoc-gen-go + protoc-gen-go-grpc 生成
│   ├── user.pb.go             # RegisterReq/Resp, LoginReq/Resp 结构体
│   └── user_grpc.pb.go        # UserClient/UserServer 接口
│
├── userclient/                # ★ goctl 生成的客户端封装
│   └── user.go                # NewUser(zrpc.Client) → 供网关调用
│
└── internal/
    ├── config/config.go       # 配置结构体（goctl 生成，你要加 MySQL 字段）
    ├── logic/                 # ★ 业务逻辑写在这里
    │   ├── registerlogic.go   #   已生成骨架，你要填充
    │   └── loginlogic.go
    ├── server/                # gRPC server 适配层（goctl 生成，不改）
    │   └── userserver.go
    └── svc/servicecontext.go  # ★ 依赖注入（你要加 Model）
```

**goctl rpc protoc 和 goctl api new 的区别：**

| | goctl rpc protoc | goctl api new |
|--|------------------|--------------|
| 生成产物 | gRPC 服务 | HTTP API 服务 |
| 入口 main | `zrpc.MustNewServer` | `rest.MustNewServer` |
| 配置结构体 | 嵌入 `zrpc.RpcServerConf` | 嵌入 `rest.RestConf` |
| 端口配置 | `ListenOn: 0.0.0.0:8881` | `Host: 0.0.0.0, Port: 8881` |
| 客户端 | 生成 `xxxclient/` 目录 | 无 |

其他 3 个 RPC（profile、post、score）的目录结构完全一样。

### 4.4 将 Model 注入 RPC 的 ServiceContext

每个 RPC 都需要自己的 Model。以 user-rpc 为例：

**修改 `app/rpc/user/internal/config/config.go`：**

```go
package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
	zrpc.RpcServerConf

	Mysql struct {
		DataSource string
	}
}
```

配置结构体嵌入 `zrpc.RpcServerConf`，这是 go-zero 自动解析 RPC 服务配置（Name、ListenOn、Etcd 等）的关键。另外加了一个 `Mysql` 字段。

**同时修改对应的 `etc/user.yaml`：**

```yaml
Name: user.rpc
ListenOn: 0.0.0.0:8881

Etcd:
  Hosts:
    - 127.0.0.1:2379
  Key: user.rpc

Mysql:
  DataSource: root:root123@tcp(127.0.0.1:3306)/forum?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai
```

yaml 里的 `Mysql.DataSource` 会自动映射到 config.go 中你定义的那个结构体。改了 config.go 就要对应改 yaml，两者结构必须一致。

**修改 `app/rpc/user/internal/svc/servicecontext.go`：**

```go
package svc

import (
	"forum/app/rpc/user/internal/config"
	"forum/app/rpc/user/model"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config    config.Config
	UserModel model.UserModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:    c,
		UserModel: model.NewUserModel(sqlx.NewMysql(c.Mysql.DataSource)),
	}
}
```

同样修改 profile-rpc、post-rpc、score-rpc 的 config.go 和 servicecontext.go（都加 Mysql DataSource + 各自的 Model）。

---

## 五、业务逻辑实现 — RPC 层

### 5.1 score-rpc: AddScore / GetScore

先写最简单的，因为 post-rpc 要调用它。

**`app/rpc/score/internal/config/config.go`：**

```go
package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
	zrpc.RpcServerConf
	Mysql struct {
		DataSource string
	}
}
```

对应的 `etc/score.yaml`：

```yaml
Name: score.rpc
ListenOn: 0.0.0.0:8884

Etcd:
  Hosts:
    - 127.0.0.1:2379
  Key: score.rpc

Mysql:
  DataSource: root:root123@tcp(127.0.0.1:3306)/forum?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai
```

**`app/rpc/score/internal/svc/servicecontext.go`：**

```go
package svc

import (
	"forum/app/rpc/score/internal/config"
	"forum/app/rpc/score/model"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config     config.Config
	ScoreModel model.ScoreModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:     c,
		ScoreModel: model.NewScoreModel(sqlx.NewMysql(c.Mysql.DataSource)),
	}
}
```

**`app/rpc/score/internal/logic/addscorelogic.go`：**

```go
package logic

import (
	"context"

	"forum/app/rpc/score/internal/svc"
	"forum/app/rpc/score/score"
	"forum/app/rpc/score/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddScoreLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddScoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddScoreLogic {
	return &AddScoreLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *AddScoreLogic) AddScore(in *score.AddScoreReq) (*score.AddScoreResp, error) {
	// 查找是否已有积分记录
	s, err := l.svcCtx.ScoreModel.FindOneByUserId(l.ctx, in.UserId)
	if err != nil && err != model.ErrNotFound {
		return nil, err
	}

	if s != nil {
		// 已有记录，更新积分
		s.Score += in.Score
		err = l.svcCtx.ScoreModel.Update(l.ctx, s)
	} else {
		// 首次加积分，插入记录
		_, err = l.svcCtx.ScoreModel.Insert(l.ctx, &model.Score{
			UserId: in.UserId,
			Score:  in.Score,
		})
	}
	if err != nil {
		return nil, err
	}

	return &score.AddScoreResp{}, nil
}
```

**`app/rpc/score/internal/logic/getscorelogic.go`：**

```go
package logic

import (
	"context"

	"forum/app/rpc/score/internal/svc"
	"forum/app/rpc/score/score"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetScoreLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetScoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetScoreLogic {
	return &GetScoreLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetScoreLogic) GetScore(in *score.GetScoreReq) (*score.GetScoreResp, error) {
	s, err := l.svcCtx.ScoreModel.FindOneByUserId(l.ctx, in.UserId)
	if err != nil {
		return &score.GetScoreResp{Score: 0}, nil
	}
	return &score.GetScoreResp{Score: s.Score}, nil
}
```

### 5.2 user-rpc: Register / Login

**`app/rpc/user/internal/logic/registerlogic.go`：**

```go
package logic

import (
	"context"

	"forum/app/rpc/user/internal/svc"
	"forum/app/rpc/user/user"
	"forum/app/rpc/user/model"

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
)

type RegisterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RegisterLogic) Register(in *user.RegisterReq) (*user.RegisterResp, error) {
	hashedPwd, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	nickname := in.Nickname
	if nickname == "" {
		nickname = in.Username
	}

	result, err := l.svcCtx.UserModel.Insert(l.ctx, &model.User{
		Username: in.Username,
		Password: string(hashedPwd),
		Nickname: nickname,
		Email:    in.Email,
	})
	if err != nil {
		return nil, err
	}

	userId, _ := result.LastInsertId()

	return &user.RegisterResp{
		Id:       userId,
		Username: in.Username,
		Nickname: nickname,
	}, nil
}
```

**`app/rpc/user/internal/logic/loginlogic.go`：**

```go
package logic

import (
	"context"
	"errors"
	"time"

	"forum/app/rpc/user/internal/svc"
	"forum/app/rpc/user/user"

	"github.com/golang-jwt/jwt/v5"
	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
)

type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *LoginLogic) Login(in *user.LoginReq) (*user.LoginResp, error) {
	u, err := l.svcCtx.UserModel.FindOneByUsername(l.ctx, in.Username)
	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	err = bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(in.Password))
	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 生成 JWT token
	now := time.Now().Unix()
	expire := int64(86400) // 24小时
	token, err := l.getJwtToken(now, expire, u.Id, l.svcCtx.Config.Auth.AccessSecret)
	if err != nil {
		return nil, err
	}

	return &user.LoginResp{
		Id:       u.Id,
		Username: u.Username,
		Nickname: u.Nickname,
		Token:    token,
	}, nil
}

func (l *LoginLogic) getJwtToken(iat, expire, userId int64, secret string) (string, error) {
	claims := jwt.MapClaims{
		"exp":    iat + expire,
		"iat":    iat,
		"userId": userId,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
```

注意 user-rpc 的 config.go 也需要 Auth 字段（JWT secret），修改 `app/rpc/user/internal/config/config.go`：

```go
package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
	zrpc.RpcServerConf
	Mysql struct {
		DataSource string
	}
	Auth struct {
		AccessSecret string
		AccessExpire int64
	}
}
```

对应的 `etc/user.yaml`（加 Auth 字段）：

```yaml
Name: user.rpc
ListenOn: 0.0.0.0:8881

Etcd:
  Hosts:
    - 127.0.0.1:2379
  Key: user.rpc

Mysql:
  DataSource: root:root123@tcp(127.0.0.1:3306)/forum?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai

Auth:
  AccessSecret: "mini-forum-jwt-secret-key-must-be-at-least-32-chars"
  AccessExpire: 86400
```

### 5.3 profile-rpc: GetProfile / UpdateProfile

**`app/rpc/profile/internal/config/config.go`：**

```go
package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
	zrpc.RpcServerConf
	Mysql struct {
		DataSource string
	}
}
```

对应的 `etc/profile.yaml`：

```yaml
Name: profile.rpc
ListenOn: 0.0.0.0:8882

Etcd:
  Hosts:
    - 127.0.0.1:2379
  Key: profile.rpc

Mysql:
  DataSource: root:root123@tcp(127.0.0.1:3306)/forum?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai
```

**`app/rpc/profile/internal/svc/servicecontext.go`：**

```go
package svc

import (
	"forum/app/rpc/profile/internal/config"
	"forum/app/rpc/profile/model"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config        config.Config
	ProfileModel  model.ProfileModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:       c,
		ProfileModel: model.NewProfileModel(sqlx.NewMysql(c.Mysql.DataSource)),
	}
}
```

**`app/rpc/profile/internal/logic/getprofilelogic.go`：**

```go
package logic

import (
	"context"

	"forum/app/rpc/profile/internal/svc"
	"forum/app/rpc/profile/profile"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetProfileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProfileLogic {
	return &GetProfileLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetProfileLogic) GetProfile(in *profile.GetProfileReq) (*profile.ProfileResp, error) {
	p, err := l.svcCtx.ProfileModel.FindOneByUserId(l.ctx, in.UserId)
	if err != nil {
		return nil, err
	}

	birthday := ""
	if p.Birthday.Valid {
		birthday = p.Birthday.Time.Format("2006-01-02")
	}

	return &profile.ProfileResp{
		Id:       p.Id,
		UserId:   p.UserId,
		Bio:      p.Bio,
		Location: p.Location,
		Website:  p.Website,
		Birthday: birthday,
	}, nil
}
```

**`app/rpc/profile/internal/logic/updateprofilelogic.go`：**

```go
package logic

import (
	"context"
	"time"

	"forum/app/rpc/profile/internal/svc"
	"forum/app/rpc/profile/profile"
	"forum/app/rpc/profile/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateProfileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateProfileLogic {
	return &UpdateProfileLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpdateProfileLogic) UpdateProfile(in *profile.UpdateProfileReq) (*profile.UpdateProfileResp, error) {
	// 先查找是否存在
	p, err := l.svcCtx.ProfileModel.FindOneByUserId(l.ctx, in.UserId)
	if err != nil {
		// 不存在则创建
		var birthday *time.Time
		if in.Birthday != "" {
			t, err := time.Parse("2006-01-02", in.Birthday)
			if err == nil {
				birthday = &t
			}
		}
		_, err = l.svcCtx.ProfileModel.Insert(l.ctx, &model.Profile{
			UserId:   in.UserId,
			Bio:      in.Bio,
			Location: in.Location,
			Website:  in.Website,
			Birthday: birthday,
		})
		return &profile.UpdateProfileResp{Ok: true}, err
	}

	// 更新
	if in.Bio != "" {
		p.Bio = in.Bio
	}
	if in.Location != "" {
		p.Location = in.Location
	}
	if in.Website != "" {
		p.Website = in.Website
	}
	if in.Birthday != "" {
		t, err := time.Parse("2006-01-02", in.Birthday)
		if err == nil {
			p.Birthday = &t
		}
	}

	err = l.svcCtx.ProfileModel.Update(l.ctx, p)
	if err != nil {
		return nil, err
	}

	return &profile.UpdateProfileResp{Ok: true}, nil
}
```

### 5.4 post-rpc: CreatePost / ListPost

**`app/rpc/post/internal/config/config.go`：**

```go
package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
	zrpc.RpcServerConf
	Mysql struct {
		DataSource string
	}
	ScoreRpc zrpc.RpcClientConf // ★ 调用 score-rpc 的客户端配置
}
```

对应的 `etc/post.yaml`：

```yaml
Name: post.rpc
ListenOn: 0.0.0.0:8883

Etcd:
  Hosts:
    - 127.0.0.1:2379
  Key: post.rpc

Mysql:
  DataSource: root:root123@tcp(127.0.0.1:3306)/forum?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai

ScoreRpc:
  Etcd:
    Hosts:
      - 127.0.0.1:2379
    Key: score.rpc
```

注意 `ScoreRpc` 用了 `zrpc.RpcClientConf` 类型，yaml 里是 `Etcd.Hosts` + `Key` 形式（通过 etcd 发现），而不是 `Target`（直连）。

**`app/rpc/post/internal/svc/servicecontext.go`：**

```go
package svc

import (
	"forum/app/rpc/post/internal/config"
	"forum/app/rpc/post/model"
	"forum/app/rpc/score/scoreclient"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config      config.Config
	PostModel   model.PostModel
	ScoreClient scoreclient.Score // ★ 调用 score-rpc 的客户端
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:    c,
		PostModel: model.NewPostModel(sqlx.NewMysql(c.Mysql.DataSource)),
		ScoreClient: scoreclient.NewScore(zrpc.MustNewClient(c.ScoreRpc)),
	}
}
```

**`app/rpc/post/internal/logic/createpostlogic.go`：**

```go
package logic

import (
	"context"

	"forum/app/rpc/post/internal/svc"
	"forum/app/rpc/post/post"
	"forum/app/rpc/post/model"
	"forum/app/rpc/score/score"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreatePostLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreatePostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePostLogic {
	return &CreatePostLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreatePostLogic) CreatePost(in *post.CreatePostReq) (*post.PostResp, error) {
	// 1. 插入帖子
	result, err := l.svcCtx.PostModel.Insert(l.ctx, &model.Post{
		UserId:  in.UserId,
		Title:   in.Title,
		Content: in.Content,
	})
	if err != nil {
		return nil, err
	}
	postId, _ := result.LastInsertId()

	// 2. ★ 微服务间通信：调用 score-rpc 加 1 分
	_, err = l.svcCtx.ScoreClient.AddScore(l.ctx, &score.AddScoreReq{
		UserId: in.UserId,
		Score:  1,
	})
	if err != nil {
		// 积分服务失败不影响发帖（只记录日志）
		logx.Errorf("add score failed: %v", err)
	}

	return &post.PostResp{
		Id:        postId,
		UserId:    in.UserId,
		Title:     in.Title,
		Content:   in.Content,
		CreatedAt: "just now",
	}, nil
}
```

**`app/rpc/post/internal/logic/listpostlogic.go`：**（需在 model 层加 FindByPage 方法，参照附录）

```go
package logic

import (
	"context"

	"forum/app/rpc/post/internal/svc"
	"forum/app/rpc/post/post"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPostLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListPostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPostLogic {
	return &ListPostLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListPostLogic) ListPost(in *post.ListPostReq) (*post.ListPostResp, error) {
	page := in.Page
	if page < 1 {
		page = 1
	}
	size := in.Size
	if size < 1 {
		size = 10
	}
	offset := (page - 1) * size

	posts, total, err := l.svcCtx.PostModel.FindByPage(l.ctx, offset, size)
	if err != nil {
		return nil, err
	}

	var list []*post.PostResp
	for _, p := range posts {
		list = append(list, &post.PostResp{
			Id:        p.Id,
			UserId:    p.UserId,
			Title:     p.Title,
			Content:   p.Content,
			CreatedAt: p.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &post.ListPostResp{
		Total: total,
		List:  list,
	}, nil
}
```

### 5.5 post model 添加 FindByPage

goctl 默认不生成分页方法，需要在可编辑的 `postmodel.go` 里添加：

**`app/rpc/post/model/postmodel.go`：**

```go
package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// 扩展自定义方法

func (m *defaultPostModel) FindByPage(ctx context.Context, offset, limit int) ([]*Post, int64, error) {
	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE deleted_at IS NULL", m.table)
	if err := m.QueryRowNoCache(&total, countQuery); err != nil {
		return nil, 0, err
	}

	var posts []*Post
	dataQuery := fmt.Sprintf("SELECT %s FROM %s WHERE deleted_at IS NULL ORDER BY created_at DESC LIMIT ? OFFSET ?",
		postRows, m.table)
	if err := m.QueryRowsNoCache(&posts, dataQuery, limit, offset); err != nil {
		return nil, 0, err
	}

	return posts, total, nil
}
```

---

## 六、API 网关

网关是唯一的 HTTP 入口，不处理任何业务逻辑，只做 **路由和编排**——收到 HTTP 请求后，调用对应的 RPC 服务，把结果返回给前端。

### 6.1 创建网关骨架

```bash
cd /home/deadnumb/GoProject/ZeroExample/forum/app
goctl api new api
```

这会在 `app/api/` 下创建标准的 HTTP API 骨架。然后用自己的 `forum.api` 覆盖。

### 6.2 定义网关契约

**`app/api/forum.api`：**

```api
syntax = "v1"

type (
	// 用户注册
	RegisterReq {
		Username string `json:"username"`
		Password string `json:"password"`
		Nickname string `json:"nickname,optional"`
		Email    string `json:"email,optional"`
	}
	RegisterResp {
		Id       int64  `json:"id"`
		Username string `json:"username"`
		Nickname string `json:"nickname"`
	}

	// 登录
	LoginReq {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	LoginResp {
		Id       int64  `json:"id"`
		Username string `json:"username"`
		Nickname string `json:"nickname"`
		Token    string `json:"token"`
	}

	// 个人资料
	ProfileResp {
		Id       int64  `json:"id"`
		UserId   int64  `json:"userId"`
		Bio      string `json:"bio"`
		Location string `json:"location"`
		Website  string `json:"website"`
		Birthday string `json:"birthday"`
	}
	UpdateProfileReq {
		Bio      string `json:"bio,optional"`
		Location string `json:"location,optional"`
		Website  string `json:"website,optional"`
		Birthday string `json:"birthday,optional"`
	}

	// 帖子
	CreatePostReq {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	PostResp {
		Id        int64  `json:"id"`
		UserId    int64  `json:"userId"`
		Title     string `json:"title"`
		Content   string `json:"content"`
		CreatedAt string `json:"createdAt"`
	}
	ListPostReq {
		Page int `json:"page,optional,default=1"`
		Size int `json:"size,optional,default=10"`
	}
	ListPostResp {
		Total int64      `json:"total"`
		List  []PostResp `json:"list"`
	}

	// 积分
	ScoreResp {
		Score int64 `json:"score"`
	}
)

service forum-api {
	// 用户注册登录（公开）
	@handler Register
	post /user/register (RegisterReq) returns (RegisterResp)

	@handler Login
	post /user/login (LoginReq) returns (LoginResp)
}

@server(
	jwt: Auth
)
service forum-api {
	// 个人资料（需 JWT）
	@handler GetProfile
	get /profile (ProfileResp)

	@handler UpdateProfile
	put /profile (UpdateProfileReq)

	// 帖子（需 JWT）
	@handler CreatePost
	post /post/create (CreatePostReq) returns (PostResp)

	@handler ListPost
	get /post/list (ListPostReq) returns (ListPostResp)

	// 积分（需 JWT）
	@handler GetScore
	get /score (ScoreResp)
}
```

> 注意：部分路由没有请求体（如 GetProfile），因为 user_id 从 JWT claims 中取。

### 6.3 用 forum.api 重新生成网关代码

```bash
cd /home/deadnumb/GoProject/ZeroExample/forum/app/api
goctl api go -api forum.api -dir . --style gozero
```

### 6.4 修改网关 config.go

**`app/api/internal/config/config.go`：**

```go
package config

import (
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf

	Auth struct {
		AccessSecret string
		AccessExpire int64
	}

	UserRpc    zrpc.RpcClientConf
	ProfileRpc zrpc.RpcClientConf
	PostRpc    zrpc.RpcClientConf
	ScoreRpc   zrpc.RpcClientConf
}
```

每个 `zrpc.RpcClientConf` 对应一个 RPC 服务。go-zero 会解析 yaml 里对应字段的 Etcd 配置，自动从 etcd 发现服务地址。

对应的 `etc/forum-api.yaml`：

```yaml
Name: forum-api
Host: 0.0.0.0
Port: 8888

Auth:
  AccessSecret: "mini-forum-jwt-secret-key-must-be-at-least-32-chars"
  AccessExpire: 86400

UserRpc:
  Etcd:
    Hosts:
      - 127.0.0.1:2379
    Key: user.rpc

ProfileRpc:
  Etcd:
    Hosts:
      - 127.0.0.1:2379
    Key: profile.rpc

PostRpc:
  Etcd:
    Hosts:
      - 127.0.0.1:2379
    Key: post.rpc

ScoreRpc:
  Etcd:
    Hosts:
      - 127.0.0.1:2379
    Key: score.rpc
```

### 6.5 修改网关 servicecontext.go

**`app/api/internal/svc/servicecontext.go`：**

```go
package svc

import (
	"forum/app/api/internal/config"
	"forum/app/rpc/user/userclient"
	"forum/app/rpc/profile/profileclient"
	"forum/app/rpc/post/postclient"
	"forum/app/rpc/score/scoreclient"

	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config       config.Config
	UserRpc      userclient.User
	ProfileRpc   profileclient.Profile
	PostRpc      postclient.Post
	ScoreRpc     scoreclient.Score
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:     c,
		UserRpc:    userclient.NewUser(zrpc.MustNewClient(c.UserRpc)),
		ProfileRpc: profileclient.NewProfile(zrpc.MustNewClient(c.ProfileRpc)),
		PostRpc:    postclient.NewPost(zrpc.MustNewClient(c.PostRpc)),
		ScoreRpc:   scoreclient.NewScore(zrpc.MustNewClient(c.ScoreRpc)),
	}
}
```

### 6.6 routes.go — 不要手动修改

因为 `forum.api` 里已经写了 `@server(jwt: Auth)`，goctl 生成的 `routes.go` 会自动加上 `rest.WithJwt()`，你 **不需要碰这个文件**。把 .api 定义好，一切自动生成。

### 6.7 编写网关 logic（编排层）

网关 logic 不操作数据库，只调用 RPC。

**`app/api/internal/logic/registerlogic.go`：**

```go
package logic

import (
	"context"

	"forum/app/api/internal/svc"
	"forum/app/api/internal/types"
	"forum/app/rpc/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegisterLogic) Register(req *types.RegisterReq) (resp *types.RegisterResp, err error) {
	// 调用 user-rpc 的 Register
	rpcResp, err := l.svcCtx.UserRpc.Register(l.ctx, &user.RegisterReq{
		Username: req.Username,
		Password: req.Password,
		Nickname: req.Nickname,
		Email:    req.Email,
	})
	if err != nil {
		return nil, err
	}

	return &types.RegisterResp{
		Id:       rpcResp.Id,
		Username: rpcResp.Username,
		Nickname: rpcResp.Nickname,
	}, nil
}
```

**`app/api/internal/logic/loginlogic.go`：**

```go
package logic

import (
	"context"

	"forum/app/api/internal/svc"
	"forum/app/api/internal/types"
	"forum/app/rpc/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginReq) (resp *types.LoginResp, err error) {
	rpcResp, err := l.svcCtx.UserRpc.Login(l.ctx, &user.LoginReq{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		return nil, err
	}

	return &types.LoginResp{
		Id:       rpcResp.Id,
		Username: rpcResp.Username,
		Nickname: rpcResp.Nickname,
		Token:    rpcResp.Token,
	}, nil
}
```

**`app/api/internal/logic/getprofilelogic.go`：**

```go
package logic

import (
	"context"
	"encoding/json"

	"forum/app/api/internal/svc"
	"forum/app/api/internal/types"
	"forum/app/rpc/profile/profile"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetProfileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProfileLogic {
	return &GetProfileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetProfileLogic) GetProfile(req *types.ProfileResp) (resp *types.ProfileResp, err error) {
	// 从 JWT claims 中获取 userId
	userId, _ := l.ctx.Value("userId").(json.Number)
	uid, _ := userId.Int64()

	rpcResp, err := l.svcCtx.ProfileRpc.GetProfile(l.ctx, &profile.GetProfileReq{
		UserId: uid,
	})
	if err != nil {
		return nil, err
	}

	return &types.ProfileResp{
		Id:       rpcResp.Id,
		UserId:   rpcResp.UserId,
		Bio:      rpcResp.Bio,
		Location: rpcResp.Location,
		Website:  rpcResp.Website,
		Birthday: rpcResp.Birthday,
	}, nil
}
```

**`app/api/internal/logic/updateprofilelogic.go`：**

```go
package logic

import (
	"context"
	"encoding/json"

	"forum/app/api/internal/svc"
	"forum/app/api/internal/types"
	"forum/app/rpc/profile/profile"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateProfileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateProfileLogic {
	return &UpdateProfileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateProfileLogic) UpdateProfile(req *types.UpdateProfileReq) (resp *types.UpdateProfileResp, err error) {
	userId, _ := l.ctx.Value("userId").(json.Number)
	uid, _ := userId.Int64()

	_, err = l.svcCtx.ProfileRpc.UpdateProfile(l.ctx, &profile.UpdateProfileReq{
		UserId:   uid,
		Bio:      req.Bio,
		Location: req.Location,
		Website:  req.Website,
		Birthday: req.Birthday,
	})
	if err != nil {
		return nil, err
	}

	return &types.UpdateProfileResp{}, nil
}
```

注意 `UpdateProfileResp` 在 types 里默认可能没有，需要在 `forum.api` 里加定义或者在 logic 里直接返回空结构体。在实际项目中建议在 api 文件里添加。

**: 调整 forum.api 加 UpdateProfileResp**

在 `forum.api` 的 type 段加：

```api
UpdateProfileResp {
	Ok bool `json:"ok"`
}
```

然后 `goctl api go` 重新生成。

**`app/api/internal/logic/createpostlogic.go`：**

```go
package logic

import (
	"context"
	"encoding/json"

	"forum/app/api/internal/svc"
	"forum/app/api/internal/types"
	"forum/app/rpc/post/post"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreatePostLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreatePostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePostLogic {
	return &CreatePostLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreatePostLogic) CreatePost(req *types.CreatePostReq) (resp *types.PostResp, err error) {
	userId, _ := l.ctx.Value("userId").(json.Number)
	uid, _ := userId.Int64()

	rpcResp, err := l.svcCtx.PostRpc.CreatePost(l.ctx, &post.CreatePostReq{
		UserId:  uid,
		Title:   req.Title,
		Content: req.Content,
	})
	if err != nil {
		return nil, err
	}

	return &types.PostResp{
		Id:        rpcResp.Id,
		UserId:    rpcResp.UserId,
		Title:     rpcResp.Title,
		Content:   rpcResp.Content,
		CreatedAt: rpcResp.CreatedAt,
	}, nil
}
```

**`app/api/internal/logic/listpostlogic.go`：**

```go
package logic

import (
	"context"

	"forum/app/api/internal/svc"
	"forum/app/api/internal/types"
	"forum/app/rpc/post/post"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPostLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListPostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPostLogic {
	return &ListPostLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListPostLogic) ListPost(req *types.ListPostReq) (resp *types.ListPostResp, err error) {
	rpcResp, err := l.svcCtx.PostRpc.ListPost(l.ctx, &post.ListPostReq{
		Page: req.Page,
		Size: req.Size,
	})
	if err != nil {
		return nil, err
	}

	var list []types.PostResp
	for _, p := range rpcResp.List {
		list = append(list, types.PostResp{
			Id:        p.Id,
			UserId:    p.UserId,
			Title:     p.Title,
			Content:   p.Content,
			CreatedAt: p.CreatedAt,
		})
	}

	return &types.ListPostResp{
		Total: rpcResp.Total,
		List:  list,
	}, nil
}
```

**`app/api/internal/logic/getscorelogic.go`：**

```go
package logic

import (
	"context"
	"encoding/json"

	"forum/app/api/internal/svc"
	"forum/app/api/internal/types"
	"forum/app/rpc/score/score"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetScoreLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetScoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetScoreLogic {
	return &GetScoreLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetScoreLogic) GetScore(req *types.ScoreResp) (resp *types.ScoreResp, err error) {
	userId, _ := l.ctx.Value("userId").(json.Number)
	uid, _ := userId.Int64()

	rpcResp, err := l.svcCtx.ScoreRpc.GetScore(l.ctx, &score.GetScoreReq{
		UserId: uid,
	})
	if err != nil {
		return nil, err
	}

	return &types.ScoreResp{
		Score: rpcResp.Score,
	}, nil
}
```

---

## 七、配置与启动

### 7.1 配置 RPC 服务的 etc/*.yaml

各个 RPC 的 yaml 在前面章节已经分别给出，不重复贴了：

| 文件 | 对应章节 |
|------|----------|
| `app/rpc/user/etc/user.yaml` | 5.2 user-rpc — 改 config.go 后紧跟 |
| `app/rpc/profile/etc/profile.yaml` | 5.3 profile-rpc — 改 config.go 后紧跟 |
| `app/rpc/post/etc/post.yaml` | 5.4 post-rpc — 改 config.go 后紧跟 |
| `app/rpc/score/etc/score.yaml` | 5.1 score-rpc — 改 config.go 后紧跟 |

### 7.2 配置网关的 etc/forum-api.yaml

配置内容跟 6.4 节改 config.go 后紧跟的 forum-api.yaml 完全一样，不再重复贴了。

### 7.3 安装依赖 & 编译

```bash
cd /home/deadnumb/GoProject/ZeroExample/forum

# 安装 bcrypt 和 JWT 库
go get golang.org/x/crypto
go get github.com/golang-jwt/jwt/v5

# 整理依赖
go mod tidy

# 编译所有 RPC 服务
cd app/rpc/user && go build -o user-rpc . && cd ../../..
cd app/rpc/profile && go build -o profile-rpc . && cd ../../..
cd app/rpc/post && go build -o post-rpc . && cd ../../..
cd app/rpc/score && go build -o score-rpc . && cd ../../..

# 编译网关
cd app/api && go build -o forum-api . && cd ../..

echo "编译完成"
```

### 7.4 启动顺序

```bash
# 保证 etcd 和 MySQL 在运行
docker compose ps

# 终端 1~4：分别启动 4 个 RPC 服务
cd /home/deadnumb/GoProject/ZeroExample/forum/app/rpc/user && ./user-rpc
cd /home/deadnumb/GoProject/ZeroExample/forum/app/rpc/profile && ./profile-rpc
cd /home/deadnumb/GoProject/ZeroExample/forum/app/rpc/post && ./post-rpc
cd /home/deadnumb/GoProject/ZeroExample/forum/app/rpc/score && ./score-rpc

# 终端 5：启动网关
cd /home/deadnumb/GoProject/ZeroExample/forum/app/api && ./forum-api
```

也可以后台运行：

```bash
cd /home/deadnumb/GoProject/ZeroExample/forum
nohup app/rpc/user/user-rpc -f app/rpc/user/etc/user.yaml > logs/user.log 2>&1 &
nohup app/rpc/profile/profile-rpc -f app/rpc/profile/etc/profile.yaml > logs/profile.log 2>&1 &
nohup app/rpc/post/post-rpc -f app/rpc/post/etc/post.yaml > logs/post.log 2>&1 &
nohup app/rpc/score/score-rpc -f app/rpc/score/etc/score.yaml > logs/score.log 2>&1 &
nohup app/api/forum-api -f app/api/etc/forum-api.yaml > logs/api.log 2>&1 &
```

### 7.5 curl 全流程验证

```bash
# 1. 注册
curl -s -X POST http://localhost:8888/user/register \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"pass123","nickname":"Alice"}' | jq

# 2. 登录
curl -s -X POST http://localhost:8888/user/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"pass123"}' | jq
# 保存返回的 token
TOKEN="<上一步返回的token>"

# 3. 初始化个人资料
curl -s -X PUT http://localhost:8888/profile \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"bio":"Hello, I am Alice!","location":"Shanghai"}' | jq

# 4. 获取个人资料
curl -s http://localhost:8888/profile \
  -H "Authorization: Bearer $TOKEN" | jq

# 5. 创建帖子
curl -s -X POST http://localhost:8888/post/create \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"title":"我的第一篇帖子","content":"Hello World!"}' | jq

# 6. 帖子列表
curl -s "http://localhost:8888/post/list?page=1&size=10" \
  -H "Authorization: Bearer $TOKEN" | jq

# 7. 查积分（验证发帖后积分 +1）
curl -s http://localhost:8888/score \
  -H "Authorization: Bearer $TOKEN" | jq
# 应该返回: {"score":1}
```

### 7.6 用 goctl docker 生成 Dockerfile 镜像部署

goctl 可以自动生成 Dockerfile，不需要手写。

```bash
cd /home/deadnumb/GoProject/ZeroExample/forum

# 语法：goctl docker --go <main.go路径> --exe <可执行文件名> --port <端口> --version <Go版本>

# 生成 5 个服务的 Dockerfile
goctl docker --go app/rpc/user/user.go --exe user-rpc --port 8881 --version 1.26 && mv Dockerfile Dockerfile.user-rpc

goctl docker --go app/rpc/profile/profile.go --exe profile-rpc --port 8882 --version 1.26 && mv Dockerfile Dockerfile.profile-rpc

goctl docker --go app/rpc/post/post.go --exe post-rpc --port 8883 --version 1.26 && mv Dockerfile Dockerfile.post-rpc

goctl docker --go app/rpc/score/score.go --exe score-rpc --port 8884 --version 1.26 && mv Dockerfile Dockerfile.score-rpc

goctl docker --go app/api/forum.go --exe forum-api --port 8888 --version 1.26 && mv Dockerfile Dockerfile.api-gateway
```

生成的 Dockerfile 放在根目录下，结构如下：

```
forum/
├── Dockerfile.user-rpc
├── Dockerfile.profile-rpc
├── Dockerfile.post-rpc
├── Dockerfile.score-rpc
├── Dockerfile.api-gateway
└── docker-compose.yml
```

goctl 生成的 Dockerfile 是多阶段构建的（golang:1.26-alpine 编译 → scratch 运行），比手写更规范（CGO_ENABLED=0、ldflags 优化、时区设置等）。

用 docker-compose 一键构建和启动：

```bash
docker compose build
docker compose up -d
```

> Docker 网络内访问 etcd 和 MySQL 需要用服务名（`etcd`、`mysql`）而不是 `127.0.0.1`，详情参考 docker-compose.yml 里的网络配置。

---

## 八、前端代码（frontend/）

### 目录推荐

```
forum/frontend/
├── index.html
├── src/
│   ├── api/
│   │   ├── request.js    # axios 实例（baseURL = http://localhost:8888）
│   │   ├── user.js       # register(), login()
│   │   ├── post.js       # createPost(), listPosts()
│   │   └── profile.js    # getProfile(), updateProfile()
│   ├── views/
│   │   ├── Register.vue
│   │   ├── Login.vue
│   │   ├── Profile.vue
│   │   └── PostList.vue
│   └── router/index.js
├── package.json
└── vite.config.js
```

### 关键点

- **只连网关一个地址**：`baseURL: http://localhost:8888`
- **自动附带 Token**：axios 拦截器从 localStorage 取 token 塞进 `Authorization: Bearer`
- **CORS 配置**：网关 `main.go` 里加 `rest.WithCors("http://localhost:5173")`

示例 axios 封装：

```javascript
// src/api/request.js
import axios from 'axios'

const request = axios.create({
  baseURL: 'http://localhost:8888',
  timeout: 10000,
})

request.interceptors.request.use(config => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

export default request
```

---

## 九、总结 — 全链路回顾

```
浏览器                     WSL 环境
┌──────┐     HTTP:8888    ┌───────────┐    gRPC (etcd发现)    ┌──────────┐
│ 前端  │ ──────────────→ │ API 网关   │ ──────────────────→ │ user-rpc │─→ MySQL
│:5173  │   JSON 请求     │ :8888      │                     │ :8881    │   user
└──────┘                 │ 编排层     │                     └──────────┘
                         │ (不操作DB) │                     ┌──────────┐
                         │            │ ──────────────────→ │profile-rpc│─→ MySQL
                         │            │                     │ :8882    │   profile
                         │            │                     └──────────┘
                         │            │ ──────────────────→ ┌──────────┐
                         │            │      ┌──────────→  │ post-rpc │─→ MySQL
                         │            │      │             │ :8883    │   post
                         │            │      │             └────┬─────┘
                         │            │      │                  │
                         │            │      │    gRPC          │
                         │            │      └─────────→ ┌──────────┐
                         │            │ ──────────────────→│ score-rpc│─→ MySQL
                         │            │                   │ :8884    │   score
                         └───────────┘                   └──────────┘
                                   etcd 服务发现 ←───────────┘
                                  (所有服务注册到这里)
```

### 你学到了什么

| 知识点 | 对应章节 |
|--------|---------|
| 契约先行：.proto 定义 RPC 接口 | 第三章 |
| goctl rpc protoc 生成 gRPC 服务 | 第四章 |
| goctl model 从 SQL 生成 CRUD | 第二章 |
| ServiceContext 依赖注入 | 第四、六章 |
| 网关编排层调用 RPC | 第六章 |
| 微服务间互调（post→score） | 第五章 |
| etcd 服务发现 | 第七章 |
| JWT 签发与验证 | 第五章 + 第六章 |
| bcrypt 密码加密 | 第五章 |
| go.mod monorepo 管理 | 第一章 |
| Docker Compose 基础设施 | 第一章 |
| curl 全流程测试 | 第七章 |

---

## 附录：常见问题

### A：goctl rpc protoc 报错 "protoc not found"

```bash
sudo apt install -y protobuf-compiler
```

### B：go mod tidy 报找不到 forum/app/rpc/xxx

确认 go.mod 里 `module forum`，所有 import 以 `forum/` 开头。

### C：etcd 连不上

```bash
docker exec forum-etcd etcdctl put test "ok"
docker exec forum-etcd etcdctl get test
# 如果 etcd 正常工作，检查 etc/*.yaml 里的 Etcd.Hosts 地址
```

### D：JWT 校验失败

网关和 user-rpc 的 `AccessSecret` 必须一致。

### E：docker compose 启动顺序问题

go-zero 的 etcd 客户端有自动重试，启动顺序不是必须严格的。但如果 RPC 在 etcd 之前启动，会重试直到连接成功。

### F：怎么停掉所有服务

```bash
# 停 Docker 容器
docker compose down

# 停后台运行的 Go 进程
pkill -f user-rpc
pkill -f profile-rpc
pkill -f post-rpc
pkill -f score-rpc
pkill -f forum-api
```
