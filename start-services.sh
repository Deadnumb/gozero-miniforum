#!/bin/bash
# 启动所有微服务（后台运行，日志写到 logs/ 目录）
# 用法: bash start-services.sh [build]
#   build — 先编译再启动

set -e

cd "$(dirname "$0")"
mkdir -p logs

export PATH=$PATH:/home/deadnumb/go/bin

if [ "$1" = "build" ]; then
  echo "编译所有服务..."
  go build -o ./app/rpc/user/user-rpc ./app/rpc/user
  go build -o ./app/rpc/profile/profile-rpc ./app/rpc/profile
  go build -o ./app/rpc/post/post-rpc ./app/rpc/post
  go build -o ./app/rpc/score/score-rpc ./app/rpc/score
  go build -o ./app/api/forum-api ./app/api
  echo "编译完成"
fi

echo "启动 user-rpc (:8881)..."
nohup ./app/rpc/user/user-rpc -f ./app/rpc/user/etc/user.yaml > logs/user.log 2>&1 &
echo $! > logs/user.pid

echo "启动 profile-rpc (:8882)..."
nohup ./app/rpc/profile/profile-rpc -f ./app/rpc/profile/etc/profile.yaml > logs/profile.log 2>&1 &
echo $! > logs/profile.pid

echo "启动 post-rpc (:8883)..."
nohup ./app/rpc/post/post-rpc -f ./app/rpc/post/etc/post.yaml > logs/post.log 2>&1 &
echo $! > logs/post.pid

echo "启动 score-rpc (:8884)..."
nohup ./app/rpc/score/score-rpc -f ./app/rpc/score/etc/score.yaml > logs/score.log 2>&1 &
echo $! > logs/score.pid

echo "启动 api-gateway (:8888)..."
nohup ./app/api/forum-api -f ./app/api/etc/forum-api.yaml > logs/api.log 2>&1 &
echo $! > logs/api.pid

echo ""
echo "✔ 所有服务已后台启动，日志在 logs/ 目录下"
echo "  查看日志: tail -f logs/*.log"
echo "  停掉所有: pkill -f \"-rpc\" && pkill forum-api"
