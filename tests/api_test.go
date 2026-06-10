package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

const baseURL = "http://localhost:8080/api/v1"

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func TestHealthCheck(t *testing.T) {
	resp, err := http.Get(baseURL + "/health")
	if err != nil {
		t.Fatalf("Failed to get health check: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var result Response
	json.Unmarshal(body, &result)

	if !result.Success {
		t.Errorf("Health check failed: %s", result.Message)
	}
}

func TestCreateDeclarationPackage(t *testing.T) {
	payload := map[string]interface{}{
		"code":   "PKG-TEST-001",
		"name":   "测试申报资料包",
		"owner":  "测试用户",
		"period": "2024-Q1",
		"remark": "测试创建",
	}

	body, _ := json.Marshal(payload)
	resp, err := http.Post(baseURL+"/declaration-packages", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("Failed to create declaration package: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", resp.StatusCode)
	}

	respBody, _ := io.ReadAll(resp.Body)
	var result Response
	json.Unmarshal(respBody, &result)

	if !result.Success {
		t.Errorf("Create declaration package failed: %s", result.Message)
	}

	fmt.Printf("Created declaration package: %v\n", result.Data)
}

func TestListDeclarationPackages(t *testing.T) {
	resp, err := http.Get(baseURL + "/declaration-packages?page=1&page_size=10")
	if err != nil {
		t.Fatalf("Failed to list declaration packages: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var result Response
	json.Unmarshal(body, &result)

	if !result.Success {
		t.Errorf("List declaration packages failed: %s", result.Message)
	}

	fmt.Printf("Listed declaration packages: %v\n", result.Data)
}

func TestStatusTransition(t *testing.T) {
	createPayload := map[string]interface{}{
		"code":   "PKG-TRANS-001",
		"name":   "状态流转测试包",
		"owner":  "测试用户",
		"period": "2024-Q1",
	}
	body, _ := json.Marshal(createPayload)
	resp, err := http.Post(baseURL+"/declaration-packages", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("Failed to create package for transition test: %v", err)
	}
	resp.Body.Close()

	transitionPayload := map[string]interface{}{
		"to_status": "collecting",
		"operator":  "测试用户",
		"remark":    "开始收集附件",
	}
	transBody, _ := json.Marshal(transitionPayload)
	transResp, err := http.Post(baseURL+"/declaration-packages/1/status", "application/json", bytes.NewBuffer(transBody))
	if err != nil {
		t.Fatalf("Failed to transition status: %v", err)
	}
	defer transResp.Body.Close()

	respBody, _ := io.ReadAll(transResp.Body)
	var result Response
	json.Unmarshal(respBody, &result)

	fmt.Printf("Status transition result: %v\n", result)
}

func TestCompletenessCalculate(t *testing.T) {
	payload := map[string]interface{}{
		"package_id": 1,
	}

	body, _ := json.Marshal(payload)
	resp, err := http.Post(baseURL+"/completeness/calculate", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("Failed to calculate completeness: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var result Response
	json.Unmarshal(respBody, &result)

	if !result.Success {
		t.Errorf("Completeness calculation failed: %s", result.Message)
	}

	fmt.Printf("Completeness calculation result: %v\n", result.Data)
}

func TestAttachmentMissingCheck(t *testing.T) {
	payload := map[string]interface{}{
		"threshold_hours": 48,
		"threshold_count": 3,
	}

	body, _ := json.Marshal(payload)
	resp, err := http.Post(baseURL+"/attachment-materials/check-missing", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("Failed to check missing attachments: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var result Response
	json.Unmarshal(respBody, &result)

	fmt.Printf("Attachment missing check result: %v\n", result.Data)
}

func TestStatisticsSummary(t *testing.T) {
	resp, err := http.Get(baseURL + "/statistics/summary")
	if err != nil {
		t.Fatalf("Failed to get statistics summary: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result Response
	json.Unmarshal(body, &result)

	if !result.Success {
		t.Errorf("Statistics summary failed: %s", result.Message)
	}

	fmt.Printf("Statistics summary: %v\n", result.Data)
}

func TestDifferenceTrace(t *testing.T) {
	payload := map[string]interface{}{
		"status": "open",
	}

	body, _ := json.Marshal(payload)
	resp, err := http.Post(baseURL+"/difference-lists/trace", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("Failed to trace difference lists: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var result Response
	json.Unmarshal(respBody, &result)

	fmt.Printf("Difference trace result: %v\n", result.Data)
}

func TestCaliberBatchImport(t *testing.T) {
	payload := map[string]interface{}{
		"items": []map[string]interface{}{
			{
				"code":           "CAL-IMPORT-001",
				"name":           "批量导入口径说明1",
				"owner":          "测试用户",
				"caliber_content": "增值税口径说明内容",
				"match_rule":     "税率匹配",
			},
			{
				"code":           "CAL-IMPORT-002",
				"name":           "批量导入口径说明2",
				"owner":          "测试用户",
				"caliber_content": "企业所得税口径说明内容",
				"match_rule":     "税率匹配",
			},
		},
	}

	body, _ := json.Marshal(payload)
	resp, err := http.Post(baseURL+"/caliber-descriptions/batch-import", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("Failed to batch import caliber descriptions: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var result Response
	json.Unmarshal(respBody, &result)

	fmt.Printf("Caliber batch import result: %v\n", result.Data)
}

func TestExceptionForceClose(t *testing.T) {
	payload := map[string]interface{}{
		"operator": "测试管理员",
		"remark":   "强制关闭测试异常",
	}

	body, _ := json.Marshal(payload)
	resp, err := http.Post(baseURL+"/exception-events/1/force-close", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("Failed to force close exception: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var result Response
	json.Unmarshal(respBody, &result)

	fmt.Printf("Exception force close result: %v\n", result)
}

func TestBatchRecalculate(t *testing.T) {
	payload := map[string]interface{}{
		"package_ids": []uint{1, 2, 3},
	}

	body, _ := json.Marshal(payload)
	resp, err := http.Post(baseURL+"/completeness/batch-recalculate", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("Failed to batch recalculate: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var result Response
	json.Unmarshal(respBody, &result)

	fmt.Printf("Batch recalculate result: %v\n", result.Data)
}

func TestArchiveSnapshot(t *testing.T) {
	payload := map[string]interface{}{
		"package_id": 6,
		"operator":   "测试管理员",
		"remark":     "创建归档快照测试",
	}

	body, _ := json.Marshal(payload)
	resp, err := http.Post(baseURL+"/archive/snapshot", "application/json", bytes.NewBuffer(body))
	if err != err {
		t.Fatalf("Failed to create archive snapshot: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var result Response
	json.Unmarshal(respBody, &result)

	fmt.Printf("Archive snapshot result: %v\n", result)
}

func TestResourceConflictCheck(t *testing.T) {
	payload := map[string]interface{}{
		"start_time": "2024-01-01T00:00:00Z",
		"end_time":   "2024-03-31T00:00:00Z",
	}

	body, _ := json.Marshal(payload)
	resp, err := http.Post(baseURL+"/tax-periods/check-conflict", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("Failed to check resource conflict: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var result Response
	json.Unmarshal(respBody, &result)

	fmt.Printf("Resource conflict check result: %v\n", result.Data)
}