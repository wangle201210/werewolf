#!/bin/bash

# AI 狼人杀游戏启动脚本

# 检查是否设置了 OPENAI_API_KEY
if [ -z "$OPENAI_API_KEY" ]; then
    echo "错误: 请先设置 OPENAI_API_KEY 环境变量"
    echo "示例: export OPENAI_API_KEY='your-api-key'"
    exit 1
fi

# 设置默认模型（如果未设置）
if [ -z "$OPENAI_MODEL" ]; then
    export OPENAI_MODEL="gpt-3.5-turbo"
    echo "使用默认模型: $OPENAI_MODEL"
fi

echo "==================================="
echo "    AI 狼人杀游戏"
echo "==================================="
echo "API Key: ${OPENAI_API_KEY:0:10}..."
echo "Model: $OPENAI_MODEL"
echo "==================================="
echo ""

# 构建并运行
echo "正在构建..."
go build -o werewolf cmd/game/main.go

if [ $? -eq 0 ]; then
    echo "构建成功，启动游戏..."
    echo ""
    ./werewolf
else
    echo "构建失败"
    exit 1
fi
