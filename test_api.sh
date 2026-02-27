#!/bin/bash

# Go + Gin 教学项目测试脚本

echo "================================"
echo "Go + Gin 教学项目 - API测试"
echo "================================"
echo ""

# 检查服务器是否运行
check_server() {
    local port=$1
    local name=$2
    if curl -s http://localhost:$port > /dev/null 2>&1; then
        echo "✅ $name 服务器运行中 (端口 $port)"
        return 0
    else
        echo "❌ $name 服务器未运行 (端口 $port)"
        echo "   请先运行: go run $3"
        return 1
    fi
}

# 测试单文件示例
test_simple() {
    echo ""
    echo "📝 测试单文件示例 (tutorial_simple.go)"
    echo "========================================"

    if ! check_server 8080 "单文件示例" "tutorial_simple.go"; then
        return
    fi

    echo ""
    echo "1️⃣ 获取所有用户 (公开接口)"
    curl -s http://localhost:8080/api/public/users | jq '.'

    echo ""
    echo "2️⃣ 获取指定用户 (公开接口)"
    curl -s http://localhost:8080/api/public/users/1 | jq '.'

    echo ""
    echo "3️⃣ 创建用户 (需要认证)"
    curl -s -X POST http://localhost:8080/api/protected/users \
      -H "Authorization: Bearer secret-token" \
      -H "Content-Type: application/json" \
      -d '{
        "name": "王五",
        "email": "wangwu@example.com",
        "age": 28
      }' | jq '.'

    echo ""
    echo "4️⃣ 测试认证失败 (无token)"
    curl -s -X POST http://localhost:8080/api/protected/users \
      -H "Content-Type: application/json" \
      -d '{
        "name": "测试",
        "email": "test@example.com",
        "age": 25
      }' | jq '.'
}

# 测试分层架构示例
test_layered() {
    echo ""
    echo "📝 测试分层架构示例 (tutorial_layered.go)"
    echo "========================================"

    if ! check_server 8081 "分层架构示例" "tutorial_layered.go"; then
        return
    fi

    echo ""
    echo "1️⃣ 创建产品"
    curl -s -X POST http://localhost:8081/api/v1/products \
      -H "Content-Type: application/json" \
      -d '{
        "name": "MacBook Pro",
        "price": 12999.99,
        "stock": 50,
        "category": "电子产品"
      }' | jq '.'

    echo ""
    echo "2️⃣ 获取所有产品"
    curl -s http://localhost:8081/api/v1/products | jq '.'

    echo ""
    echo "3️⃣ 获取指定产品"
    curl -s http://localhost:8081/api/v1/products/1 | jq '.'

    echo ""
    echo "4️⃣ 更新产品"
    curl -s -X PUT http://localhost:8081/api/v1/products/1 \
      -H "Content-Type: application/json" \
      -d '{
        "name": "MacBook Pro M3",
        "price": 13999.99,
        "stock": 30,
        "category": "电子产品"
      }' | jq '.'

    echo ""
    echo "5️⃣ 再次获取产品（验证更新）"
    curl -s http://localhost:8081/api/v1/products/1 | jq '.'
}

# 主菜单
show_menu() {
    echo ""
    echo "请选择要测试的示例:"
    echo "1) 单文件示例 (tutorial_simple.go - 端口8080)"
    echo "2) 分层架构示例 (tutorial_layered.go - 端口8081)"
    echo "3) 测试所有"
    echo "4) 退出"
    echo ""
    read -p "请输入选项 (1-4): " choice

    case $choice in
        1)
            test_simple
            show_menu
            ;;
        2)
            test_layered
            show_menu
            ;;
        3)
            test_simple
            test_layered
            show_menu
            ;;
        4)
            echo "再见！"
            exit 0
            ;;
        *)
            echo "无效选项，请重新选择"
            show_menu
            ;;
    esac
}

# 检查jq是否安装
if ! command -v jq &> /dev/null; then
    echo "⚠️  警告: 未安装jq，JSON输出将不会格式化"
    echo "   安装方法: brew install jq (macOS) 或 apt-get install jq (Linux)"
    echo ""
fi

# 启动菜单
show_menu
