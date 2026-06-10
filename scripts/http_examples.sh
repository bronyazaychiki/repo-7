#!/bin/bash

BASE_URL="http://localhost:8080/api/v1"

echo "=== 税务资料包复核状态流转 API 测试脚本 ==="
echo ""

echo "1. 健康检查"
curl -s "${BASE_URL}/health" | jq .
echo ""

echo "2. 创建申报资料包"
curl -s -X POST "${BASE_URL}/declaration-packages" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "PKG-HTTP-001",
    "name": "HTTP测试申报资料包",
    "owner": "HTTP测试用户",
    "period": "2024-Q1",
    "remark": "通过HTTP脚本创建"
  }' | jq .
echo ""

echo "3. 获取申报资料包列表"
curl -s "${BASE_URL}/declaration-packages?page=1&page_size=10" | jq .
echo ""

echo "4. 按编号获取申报资料包"
curl -s "${BASE_URL}/declaration-packages/code/PKG-2024-001" | jq .
echo ""

echo "5. 状态流转（从draft到collecting）"
curl -s -X POST "${BASE_URL}/declaration-packages/1/status" \
  -H "Content-Type: application/json" \
  -d '{
    "to_status": "collecting",
    "operator": "HTTP测试用户",
    "remark": "开始收集附件"
  }' | jq .
echo ""

echo "6. 获取操作历史"
curl -s "${BASE_URL}/declaration-packages/1/history" | jq .
echo ""

echo "7. 创建发票汇总"
curl -s -X POST "${BASE_URL}/invoice-summaries" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "INV-HTTP-001",
    "name": "HTTP测试发票汇总",
    "owner": "HTTP测试用户",
    "output_summary": "销项发票50张，总额250万元",
    "input_summary": "进项发票40张，总额200万元",
    "total_amount": 500000,
    "package_id": 1
  }' | jq .
echo ""

echo "8. 创建纳税期间"
curl -s -X POST "${BASE_URL}/tax-periods" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "TP-HTTP-001",
    "name": "HTTP测试纳税期间",
    "owner": "HTTP测试用户",
    "period_start": "2024-01-01T00:00:00Z",
    "period_end": "2024-03-31T00:00:00Z",
    "input_list": "进项清单HTTP测试",
    "remark": "HTTP测试创建"
  }' | jq .
echo ""

echo "9. 占用纳税期间资源"
curl -s -X POST "${BASE_URL}/tax-periods/1/occupy" \
  -H "Content-Type: application/json" \
  -d '{
    "operator": "HTTP测试用户"
  }' | jq .
echo ""

echo "10. 检查资源冲突"
curl -s -X POST "${BASE_URL}/tax-periods/check-conflict" \
  -H "Content-Type: application/json" \
  -d '{
    "start_time": "2024-01-01T00:00:00Z",
    "end_time": "2024-03-31T00:00:00Z"
  }' | jq .
echo ""

echo "11. 批量导入口径说明"
curl -s -X POST "${BASE_URL}/caliber-descriptions/batch-import" \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {
        "code": "CAL-HTTP-001",
        "name": "HTTP批量导入口径说明1",
        "owner": "HTTP测试用户",
        "caliber_content": "增值税口径说明内容",
        "match_rule": "税率匹配"
      },
      {
        "code": "CAL-HTTP-002",
        "name": "HTTP批量导入口径说明2",
        "owner": "HTTP测试用户",
        "caliber_content": "企业所得税口径说明内容",
        "match_rule": "税率匹配"
      }
    ]
  }' | jq .
echo ""

echo "12. 创建附件材料"
curl -s -X POST "${BASE_URL}/attachment-materials" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "ATT-HTTP-001",
    "name": "HTTP测试附件材料",
    "owner": "HTTP测试用户",
    "period": "2024-Q1",
    "file_path": "/files/http_test.pdf",
    "file_size": 1024000,
    "package_id": 1
  }' | jq .
echo ""

echo "13. 标记附件为已上传"
curl -s -X POST "${BASE_URL}/attachment-materials/1/upload" \
  -H "Content-Type: application/json" \
  -d '{
    "operator": "HTTP测试用户"
  }' | jq .
echo ""

echo "14. 检查附件缺失异常"
curl -s -X POST "${BASE_URL}/attachment-materials/check-missing" \
  -H "Content-Type: application/json" \
  -d '{
    "threshold_hours": 48,
    "threshold_count": 3
  }' | jq .
echo ""

echo "15. 计算资料完整率"
curl -s -X POST "${BASE_URL}/completeness/calculate" \
  -H "Content-Type: application/json" \
  -d '{
    "package_id": 1
  }' | jq .
echo ""

echo "16. 批量重算完整率"
curl -s -X POST "${BASE_URL}/completeness/batch-recalculate" \
  -H "Content-Type: application/json" \
  -d '{
    "package_ids": [1, 2, 3]
  }' | jq .
echo ""

echo "17. 创建差异清单"
curl -s -X POST "${BASE_URL}/difference-lists" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "DIFF-HTTP-001",
    "name": "HTTP测试差异清单",
    "owner": "HTTP测试用户",
    "difference_type": "金额差异",
    "difference_value": 10000,
    "attachment_pack": "附件包HTTP测试",
    "package_id": 1
  }' | jq .
echo ""

echo "18. 差异清单追溯"
curl -s -X POST "${BASE_URL}/difference-lists/trace" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "open"
  }' | jq .
echo ""

echo "19. 获取差异关闭率分析"
curl -s "${BASE_URL}/difference-lists/close-rate" | jq .
echo ""

echo "20. 创建异常事件"
curl -s -X POST "${BASE_URL}/exception-events" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "EXC-HTTP-001",
    "name": "HTTP测试异常事件",
    "owner": "HTTP测试用户",
    "event_type": "attachment_missing",
    "priority": "high",
    "risk_level": 3,
    "risk_explanation": "附件缺失超过阈值",
    "package_id": 1
  }' | jq .
echo ""

echo "21. 开始处理异常"
curl -s -X POST "${BASE_URL}/exception-events/1/handle" \
  -H "Content-Type: application/json" \
  -d '{
    "operator": "HTTP测试用户"
  }' | jq .
echo ""

echo "22. 强制关闭异常"
curl -s -X POST "${BASE_URL}/exception-events/1/force-close" \
  -H "Content-Type: application/json" \
  -d '{
    "operator": "HTTP测试管理员",
    "remark": "强制关闭测试异常"
  }' | jq .
echo ""

echo "23. 获取统计摘要"
curl -s "${BASE_URL}/statistics/summary" | jq .
echo ""

echo "24. 按角色获取统计"
curl -s "${BASE_URL}/statistics/by-role/张三" | jq .
echo ""

echo "25. 按异常类型获取统计"
curl -s "${BASE_URL}/statistics/by-type/attachment_missing" | jq .
echo ""

echo "=== 测试完成 ==="