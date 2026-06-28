#!/bin/bash
# 启动基础设施：etcd + MySQL
# 用法: bash start-infra.sh

set -e

# 创建 Docker 网络（如果不存在）
if ! docker network inspect forum-network &>/dev/null; then
  echo "创建 forum-network..."
  docker network create forum-network
fi

# ---------- etcd ----------
echo "启动 etcd..."
docker rm -f forum-etcd 2>/dev/null || true
docker run -d \
  --name forum-etcd \
  --network forum-network \
  --restart unless-stopped \
  -p 2379:2379 \
  -e ALLOW_NONE_AUTHENTICATION=yes \
  -e ETCD_ADVERTISE_CLIENT_URLS=http://127.0.0.1:2379 \
  bitnami/etcd:3.5

# ---------- MySQL ----------
echo "启动 MySQL..."
docker rm -f forum-mysql 2>/dev/null || true
docker run -d \
  --name forum-mysql \
  --network forum-network \
  --restart unless-stopped \
  -p 3306:3306 \
  -e MYSQL_ROOT_PASSWORD=root123 \
  -e MYSQL_DATABASE=forum \
  -v forum-mysql-data:/var/lib/mysql \
  mysql:8.0 \
  --character-set-server=utf8mb4 \
  --collation-server=utf8mb4_unicode_ci

# 等待 MySQL 就绪
echo -n "等待 MySQL 启动..."
for i in $(seq 1 30); do
  if docker exec forum-mysql mysql -uroot -proot123 -e "SELECT 1" &>/dev/null; then
    echo " 就绪！"
    break
  fi
  echo -n "."
  sleep 1
done

# 建表
echo "执行建表脚本..."
for sql_file in db/*.sql; do
  echo "  $sql_file"
  docker exec -i forum-mysql mysql -uroot -proot123 forum < "$sql_file"
done

echo ""
echo "✔ 基础设施启动完成！"
echo "  etcd:  http://127.0.0.1:2379"
echo "  MySQL: mysql -h127.0.0.1 -uroot -proot123 forum"
