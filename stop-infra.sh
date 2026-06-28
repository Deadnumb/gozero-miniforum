#!/bin/bash
# 停掉基础设施
# 用法: bash stop-infra.sh

echo "停掉 etcd 和 MySQL..."
docker rm -f forum-etcd forum-mysql 2>/dev/null || true

# 可选：删掉数据卷（数据就没了）
if [ "$1" = "--rm-data" ]; then
  echo "删除 MySQL 数据卷..."
  docker volume rm forum-mysql-data 2>/dev/null || true
fi

echo "✔ 已停止。"

# 查看剩余运行中的容器
docker ps --format "table {{.Names}}\t{{.Status}}" 2>/dev/null
