#!/bin/bash

# 狼人杀游戏运行脚本
# 将日志输出到文件，方便查看和分析

# 设置日志文件路径
LOG_DIR="./logs"
TIMESTAMP=$(date +"%Y%m%d_%H%M%S")
LOG_FILE="${LOG_DIR}/game_${TIMESTAMP}.log"

# 创建日志目录（如果不存在）
mkdir -p "${LOG_DIR}"

echo "==================================="
echo "狼人杀游戏启动"
echo "==================================="
echo "日志文件: ${LOG_FILE}"
echo "开始时间: $(date '+%Y-%m-%d %H:%M:%S')"
echo ""

# 检查环境变量
if [ -z "$OPENAI_API_KEY" ]; then
    echo "⚠️  警告: OPENAI_API_KEY 环境变量未设置"
    echo "请先设置 API Key:"
    echo "  export OPENAI_API_KEY='your-key'"
    exit 1
fi

if [ -z "$OPENAI_MODEL" ]; then
    echo "⚠️  警告: OPENAI_MODEL 环境变量未设置，使用默认值"
    export OPENAI_MODEL="gpt-3.5-turbo"
fi

echo "API模型: ${OPENAI_MODEL}"
echo ""
echo "游戏运行中，请稍候..."
echo "（实时日志正在写入 ${LOG_FILE}）"
echo ""

# 运行游戏，同时输出到终端和日志文件
go run cmd/game/main.go 2>&1 | tee "${LOG_FILE}"

# 记录结束时间
echo "" >> "${LOG_FILE}"
echo "==================================" >> "${LOG_FILE}"
echo "游戏结束时间: $(date '+%Y-%m-%d %H:%M:%S')" >> "${LOG_FILE}"
echo "==================================" >> "${LOG_FILE}"

echo ""
echo "==================================="
echo "游戏已结束"
echo "==================================="
echo "日志已保存到: ${LOG_FILE}"
echo "查看日志: cat ${LOG_FILE}"
echo "结束时间: $(date '+%Y-%m-%d %H:%M:%S')"
