#!/bin/bash

# 狼人杀游戏运行脚本（静默模式）
# 所有日志只输出到文件，终端只显示进度信息

# 设置日志文件路径
LOG_DIR="./logs"
TIMESTAMP=$(date +"%Y%m%d_%H%M%S")
LOG_FILE="${LOG_DIR}/game_${TIMESTAMP}.log"

# 创建日志目录（如果不存在）
mkdir -p "${LOG_DIR}"

echo "==================================="
echo "狼人杀游戏启动（静默模式）"
echo "==================================="
echo "日志文件: ${LOG_FILE}"
echo "开始时间: $(date '+%Y-%m-%d %H:%M:%S')"
echo ""

# 检查环境变量
if [ -z "$OPENAI_API_KEY" ]; then
    echo "⚠️  错误: OPENAI_API_KEY 环境变量未设置"
    echo "请先设置 API Key:"
    echo "  export OPENAI_API_KEY='your-key'"
    exit 1
fi

if [ -z "$OPENAI_MODEL" ]; then
    export OPENAI_MODEL="gpt-3.5-turbo"
fi

echo "API模型: ${OPENAI_MODEL}"
echo ""
echo "游戏运行中..."
echo "（日志写入 ${LOG_FILE}）"
echo ""

# 运行游戏，所有输出重定向到日志文件
{
    echo "==================================="
    echo "游戏开始时间: $(date '+%Y-%m-%d %H:%M:%S')"
    echo "API模型: ${OPENAI_MODEL}"
    echo "==================================="
    echo ""

    go run cmd/game/main.go 2>&1

    EXIT_CODE=$?

    echo ""
    echo "==================================="
    echo "游戏结束时间: $(date '+%Y-%m-%d %H:%M:%S')"
    echo "退出代码: ${EXIT_CODE}"
    echo "==================================="

    exit ${EXIT_CODE}
} > "${LOG_FILE}" 2>&1

# 检查游戏是否成功完成
if [ $? -eq 0 ]; then
    echo "✅ 游戏成功完成"
else
    echo "❌ 游戏异常退出"
fi

echo ""
echo "==================================="
echo "日志已保存到: ${LOG_FILE}"
echo "==================================="
echo ""
echo "查看完整日志:"
echo "  cat ${LOG_FILE}"
echo ""
echo "查看最后50行:"
echo "  tail -50 ${LOG_FILE}"
echo ""
echo "搜索关键词（如'狼人'）:"
echo "  grep '狼人' ${LOG_FILE}"
echo ""
echo "结束时间: $(date '+%Y-%m-%d %H:%M:%S')"
