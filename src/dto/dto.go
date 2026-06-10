package dto

import "time"

type BaseResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type ErrorResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Error   string `json:"error,omitempty"`
}

type PaginationRequest struct {
	Page     int `query:"page" json:"page"`
	PageSize int `query:"page_size" json:"page_size"`
}

type PaginationResponse struct {
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

type DeclarationPackageCreate struct {
	Code   string `json:"code" validate:"required"`
	Name   string `json:"name" validate:"required"`
	Owner  string `json:"owner" validate:"required"`
	Period string `json:"period" validate:"required"`
	Remark string `json:"remark"`
}

type DeclarationPackageUpdate struct {
	Name   string `json:"name"`
	Owner  string `json:"owner"`
	Period string `json:"period"`
	Remark string `json:"remark"`
}

type DeclarationPackageResponse struct {
	ID         uint      `json:"id"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	Status     string    `json:"status"`
	Owner      string    `json:"owner"`
	Period     string    `json:"period"`
	Remark     string    `json:"remark"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type DeclarationPackageListResponse struct {
	PaginationResponse
	Items []DeclarationPackageResponse `json:"items"`
}

type StatusTransitionRequest struct {
	ToStatus string `json:"to_status" validate:"required"`
	Operator string `json:"operator" validate:"required"`
	Remark   string `json:"remark"`
}

type InvoiceSummaryCreate struct {
	Code          string  `json:"code" validate:"required"`
	Name          string  `json:"name" validate:"required"`
	Owner         string  `json:"owner" validate:"required"`
	OutputSummary string  `json:"output_summary"`
	InputSummary  string  `json:"input_summary"`
	TotalAmount   float64 `json:"total_amount"`
	Remark        string  `json:"remark"`
	PackageID     *uint   `json:"package_id"`
}

type InvoiceSummaryUpdate struct {
	Name          string  `json:"name"`
	OutputSummary string  `json:"output_summary"`
	InputSummary  string  `json:"input_summary"`
	TotalAmount   float64 `json:"total_amount"`
	Remark        string  `json:"remark"`
}

type InvoiceSummaryResponse struct {
	ID            uint      `json:"id"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	Status        string    `json:"status"`
	Owner         string    `json:"owner"`
	OutputSummary string    `json:"output_summary"`
	InputSummary  string    `json:"input_summary"`
	TotalAmount   float64   `json:"total_amount"`
	Remark        string    `json:"remark"`
	PackageID     *uint     `json:"package_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type TaxPeriodCreate struct {
	Code        string    `json:"code" validate:"required"`
	Name        string    `json:"name" validate:"required"`
	Owner       string    `json:"owner" validate:"required"`
	PeriodStart time.Time `json:"period_start" validate:"required"`
	PeriodEnd   time.Time `json:"period_end" validate:"required"`
	InputList   string    `json:"input_list"`
	Remark      string    `json:"remark"`
}

type TaxPeriodUpdate struct {
	Name        string    `json:"name"`
	InputList   string    `json:"input_list"`
	Remark      string    `json:"remark"`
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
}

type TaxPeriodResponse struct {
	ID           uint      `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	Status       string    `json:"status"`
	Owner        string    `json:"owner"`
	PeriodStart  time.Time `json:"period_start"`
	PeriodEnd    time.Time `json:"period_end"`
	InputList    string    `json:"input_list"`
	Remark       string    `json:"remark"`
	ResourceLock bool      `json:"resource_lock"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CaliberDescriptionCreate struct {
	Code           string `json:"code" validate:"required"`
	Name           string `json:"name" validate:"required"`
	Owner          string `json:"owner" validate:"required"`
	CaliberContent string `json:"caliber_content"`
	MatchRule      string `json:"match_rule"`
	Remark         string `json:"remark"`
	PackageID      *uint  `json:"package_id"`
	PeriodID       *uint  `json:"period_id"`
}

type CaliberDescriptionUpdate struct {
	Name           string `json:"name"`
	CaliberContent string `json:"caliber_content"`
	MatchRule      string `json:"match_rule"`
	Remark         string `json:"remark"`
}

type CaliberDescriptionResponse struct {
	ID             uint      `json:"id"`
	Code           string    `json:"code"`
	Name           string    `json:"name"`
	Status         string    `json:"status"`
	Owner          string    `json:"owner"`
	CaliberContent string    `json:"caliber_content"`
	MatchRule      string    `json:"match_rule"`
	Remark         string    `json:"remark"`
	PackageID      *uint     `json:"package_id"`
	PeriodID       *uint     `json:"period_id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CaliberImportRequest struct {
	Items []CaliberImportItem `json:"items" validate:"required,dive"`
}

type CaliberImportItem struct {
	Code           string `json:"code" validate:"required"`
	Name           string `json:"name" validate:"required"`
	Owner          string `json:"owner" validate:"required"`
	CaliberContent string `json:"caliber_content"`
	MatchRule      string `json:"match_rule"`
	PeriodCode     string `json:"period_code"`
	PackageCode    string `json:"package_code"`
}

type CaliberImportResponse struct {
	TotalRows   int                       `json:"total_rows"`
	SuccessRows int                       `json:"success_rows"`
	FailedRows  int                       `json:"failed_rows"`
	Results     []CaliberImportResultItem `json:"results"`
}

type CaliberImportResultItem struct {
	Row       int    `json:"row"`
	Code      string `json:"code"`
	Success   bool   `json:"success"`
	Error     string `json:"error,omitempty"`
}

type DifferenceListCreate struct {
	Code            string  `json:"code" validate:"required"`
	Name            string  `json:"name" validate:"required"`
	Owner           string  `json:"owner" validate:"required"`
	DifferenceType  string  `json:"difference_type"`
	DifferenceValue float64 `json:"difference_value"`
	AttachmentPack  string  `json:"attachment_pack"`
	Remark          string  `json:"remark"`
	PackageID       *uint   `json:"package_id"`
}

type DifferenceListUpdate struct {
	Name            string  `json:"name"`
	DifferenceType  string  `json:"difference_type"`
	DifferenceValue float64 `json:"difference_value"`
	AttachmentPack  string  `json:"attachment_pack"`
	Remark          string  `json:"remark"`
}

type DifferenceListResponse struct {
	ID              uint       `json:"id"`
	Code            string     `json:"code"`
	Name            string     `json:"name"`
	Status          string     `json:"status"`
	Owner           string     `json:"owner"`
	DifferenceType  string     `json:"difference_type"`
	DifferenceValue float64    `json:"difference_value"`
	CloseType       string     `json:"close_type"`
	AttachmentPack  string     `json:"attachment_pack"`
	Remark          string     `json:"remark"`
	PackageID       *uint      `json:"package_id"`
	ResolvedAt      *time.Time `json:"resolved_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type DifferenceTraceRequest struct {
	BatchCode string     `query:"batch_code" json:"batch_code"`
	StartTime *time.Time `query:"start_time" json:"start_time"`
	EndTime   *time.Time `query:"end_time" json:"end_time"`
	Status    string     `query:"status" json:"status"`
}

type DifferenceTraceResponse struct {
	Items []DifferenceTraceItem `json:"items"`
}

type DifferenceTraceItem struct {
	ID              uint       `json:"id"`
	Code            string     `json:"code"`
	Name            string     `json:"name"`
	Status          string     `json:"status"`
	Owner           string     `json:"owner"`
	DifferenceType  string     `json:"difference_type"`
	DifferenceValue float64    `json:"difference_value"`
	CloseType       string     `json:"close_type"`
	CreatedAt       time.Time  `json:"created_at"`
	ResolvedAt      *time.Time `json:"resolved_at"`
	Operations      []OperationHistoryItem `json:"operations"`
}

type OperationHistoryItem struct {
	ID         uint      `json:"id"`
	Entity     string    `json:"entity"`
	EntityID   uint      `json:"entity_id"`
	Action     string    `json:"action"`
	FromStatus string    `json:"from_status"`
	ToStatus   string    `json:"to_status"`
	Operator   string    `json:"operator"`
	CreatedAt  time.Time `json:"created_at"`
	Remark     string    `json:"remark"`
}

type AttachmentMaterialCreate struct {
	Code     string `json:"code" validate:"required"`
	Name     string `json:"name" validate:"required"`
	Owner    string `json:"owner" validate:"required"`
	Period   string `json:"period" validate:"required"`
	FilePath string `json:"file_path"`
	FileSize int64  `json:"file_size"`
	Remark   string `json:"remark"`
	PackageID *uint `json:"package_id"`
}

type AttachmentMaterialUpdate struct {
	Name     string `json:"name"`
	FilePath string `json:"file_path"`
	FileSize int64  `json:"file_size"`
	Remark   string `json:"remark"`
}

type AttachmentMaterialResponse struct {
	ID            uint       `json:"id"`
	Code          string     `json:"code"`
	Name          string     `json:"name"`
	Status        string     `json:"status"`
	Owner         string     `json:"owner"`
	Period        string     `json:"period"`
	FilePath      string     `json:"file_path"`
	FileSize      int64      `json:"file_size"`
	UploadedAt    *time.Time `json:"uploaded_at"`
	VerifiedAt    *time.Time `json:"verified_at"`
	MissingHours  int        `json:"missing_hours"`
	Remark        string     `json:"remark"`
	PackageID     *uint      `json:"package_id"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type AttachmentMissingCheckRequest struct {
	ThresholdHours int       `json:"threshold_hours"`
	ThresholdCount int       `json:"threshold_count"`
	StartTime      *time.Time `json:"start_time"`
	EndTime        *time.Time `json:"end_time"`
}

type AttachmentMissingCheckResponse struct {
	TotalChecked      int                          `json:"total_checked"`
	MissingCount      int                          `json:"missing_count"`
	HighRiskCount     int                          `json:"high_risk_count"`
	Exceptions        []AttachmentMissingException `json:"exceptions"`
}

type AttachmentMissingException struct {
	AttachmentCode string `json:"attachment_code"`
	AttachmentName string `json:"attachment_name"`
	PackageCode    string `json:"package_code"`
	MissingHours   int    `json:"missing_hours"`
	RiskLevel      int    `json:"risk_level"`
	RiskExplanation string `json:"risk_explanation"`
}

type SubmissionRecordCreate struct {
	Code          string `json:"code" validate:"required"`
	Name          string `json:"name" validate:"required"`
	Owner         string `json:"owner" validate:"required"`
	OutputSummary string `json:"output_summary"`
	Remark        string `json:"remark"`
	PackageID     *uint  `json:"package_id"`
}

type SubmissionRecordUpdate struct {
	Name          string `json:"name"`
	OutputSummary string `json:"output_summary"`
	Remark        string `json:"remark"`
}

type SubmissionRecordResponse struct {
	ID            uint       `json:"id"`
	Code          string     `json:"code"`
	Name          string     `json:"name"`
	Status        string     `json:"status"`
	Owner         string     `json:"owner"`
	OutputSummary string     `json:"output_summary"`
	SubmittedAt   *time.Time `json:"submitted_at"`
	Remark        string     `json:"remark"`
	PackageID     *uint      `json:"package_id"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type ProcessRecordCreate struct {
	Code       string `json:"code" validate:"required"`
	Name       string `json:"name" validate:"required"`
	Owner      string `json:"owner" validate:"required"`
	InputList  string `json:"input_list"`
	Remark     string `json:"remark"`
	PackageID  *uint  `json:"package_id"`
}

type ProcessRecordUpdate struct {
	Name          string `json:"name"`
	InputList     string `json:"input_list"`
	ProcessResult string `json:"process_result"`
	Remark        string `json:"remark"`
}

type ProcessRecordResponse struct {
	ID            uint       `json:"id"`
	Code          string     `json:"code"`
	Name          string     `json:"name"`
	Status        string     `json:"status"`
	Owner         string     `json:"owner"`
	InputList     string     `json:"input_list"`
	ProcessResult string     `json:"process_result"`
	CompletedAt   *time.Time `json:"completed_at"`
	Remark        string     `json:"remark"`
	PackageID     *uint      `json:"package_id"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type ExceptionEventCreate struct {
	Code            string `json:"code" validate:"required"`
	Name            string `json:"name" validate:"required"`
	Owner           string `json:"owner" validate:"required"`
	EventType       string `json:"event_type" validate:"required"`
	Priority        string `json:"priority"`
	CaliberNote     string `json:"caliber_note"`
	RiskLevel       int    `json:"risk_level"`
	RiskExplanation string `json:"risk_explanation"`
	Remark          string `json:"remark"`
	PackageID       *uint  `json:"package_id"`
	AttachmentID    *uint  `json:"attachment_id"`
}

type ExceptionEventUpdate struct {
	Name            string `json:"name"`
	Priority        string `json:"priority"`
	CaliberNote     string `json:"caliber_note"`
	RiskLevel       int    `json:"risk_level"`
	RiskExplanation string `json:"risk_explanation"`
	Remark          string `json:"remark"`
}

type ExceptionEventResponse struct {
	ID              uint       `json:"id"`
	Code            string     `json:"code"`
	Name            string     `json:"name"`
	Status          string     `json:"status"`
	Owner           string     `json:"owner"`
	EventType       string     `json:"event_type"`
	Priority        string     `json:"priority"`
	CaliberNote     string     `json:"caliber_note"`
	RiskLevel       int        `json:"risk_level"`
	RiskExplanation string     `json:"risk_explanation"`
	ResolvedAt      *time.Time `json:"resolved_at"`
	Remark          string     `json:"remark"`
	PackageID       *uint      `json:"package_id"`
	AttachmentID    *uint      `json:"attachment_id"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type ExceptionCloseRequest struct {
	Operator string `json:"operator" validate:"required"`
	Remark   string `json:"remark"`
}

type CompletenessCalculateRequest struct {
	PackageID uint `json:"package_id" validate:"required"`
}

type CompletenessCalculateResponse struct {
	PackageID                   uint                     `json:"package_id"`
	PackageCode                 string                   `json:"package_code"`
	PackageName                 string                   `json:"package_name"`
	TotalScore                  float64                  `json:"total_score"`
	ScoreBreakdown              CompletenessScoreBreakdown `json:"score_breakdown"`
	Explanation                 string                   `json:"explanation"`
	Details                     []CompletenessDetail     `json:"details"`
}

type CompletenessScoreBreakdown struct {
	DeclarationPackageStatus float64 `json:"declaration_package_status"`
	InvoiceSummaryComplete   float64 `json:"invoice_summary_complete"`
	AttachmentTimeliness     float64 `json:"attachment_timeliness"`
	ExceptionCount           float64 `json:"exception_count"`
}

type CompletenessDetail struct {
	ItemName  string  `json:"item_name"`
	ItemScore float64 `json:"item_score"`
	Weight    float64 `json:"weight"`
	Reason    string  `json:"reason"`
}

type StatisticsRequest struct {
	StartDate *time.Time `query:"start_date" json:"start_date"`
	EndDate   *time.Time `query:"end_date" json:"end_date"`
	Role      string     `query:"role" json:"role"`
	Status    string     `query:"status" json:"status"`
	ExceptionType string `query:"exception_type" json:"exception_type"`
}

type StatisticsResponse struct {
	DeclarationPackages DeclarationPackageStats `json:"declaration_packages"`
	InvoiceSummaries    InvoiceSummaryStats    `json:"invoice_summaries"`
	TaxPeriods          TaxPeriodStats         `json:"tax_periods"`
	Attachments         AttachmentStats        `json:"attachments"`
	Exceptions         ExceptionStats         `json:"exceptions"`
	Differences        DifferenceStats        `json:"differences"`
}

type DeclarationPackageStats struct {
	Total     int64            `json:"total"`
	ByStatus  map[string]int64 `json:"by_status"`
	ByOwner   map[string]int64 `json:"by_owner"`
}

type InvoiceSummaryStats struct {
	Total      int64            `json:"total"`
	ByStatus   map[string]int64 `json:"by_status"`
	TotalAmount float64         `json:"total_amount"`
}

type TaxPeriodStats struct {
	Total    int64            `json:"total"`
	ByStatus map[string]int64 `json:"by_status"`
}

type AttachmentStats struct {
	Total          int64            `json:"total"`
	Missing        int64            `json:"missing"`
	Verified       int64            `json:"verified"`
	MissingRate    float64          `json:"missing_rate"`
}

type ExceptionStats struct {
	Total        int64            `json:"total"`
	ByType       map[string]int64 `json:"by_type"`
	ByPriority   map[string]int64 `json:"by_priority"`
	ByStatus     map[string]int64 `json:"by_status"`
}

type DifferenceStats struct {
	Total        int64            `json:"total"`
	ByStatus     map[string]int64 `json:"by_status"`
	ByCloseType  map[string]int64 `json:"by_close_type"`
	CloseRate    float64          `json:"close_rate"`
	CloseRateBreakdown CloseRateBreakdown `json:"close_rate_breakdown"`
}

type CloseRateBreakdown struct {
	Normal   float64 `json:"normal"`
	Abnormal float64 `json:"abnormal"`
	Timeout  float64 `json:"timeout"`
	Manual   float64 `json:"manual"`
}

type HealthCheckResponse struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
	Database  string `json:"database"`
}

type ArchiveSnapshotRequest struct {
	PackageID uint   `json:"package_id" validate:"required"`
	Operator  string `json:"operator" validate:"required"`
	Remark    string `json:"remark"`
}

type ArchiveSnapshotResponse struct {
	SnapshotID   uint      `json:"snapshot_id"`
	PackageID    uint      `json:"package_id"`
	PackageCode  string    `json:"package_code"`
	SnapshotTime time.Time `json:"snapshot_time"`
	Operator     string    `json:"operator"`
	Status       string    `json:"status"`
}

type BatchRecalculateRequest struct {
	PackageIDs []uint `json:"package_ids" validate:"required"`
}

type BatchRecalculateResponse struct {
	Total     int                            `json:"total"`
	Success   int                            `json:"success"`
	Failed    int                            `json:"failed"`
	Results   []RecalculateResultItem       `json:"results"`
}

type RecalculateResultItem struct {
	PackageID uint    `json:"package_id"`
	Success   bool    `json:"success"`
	Score     float64 `json:"score,omitempty"`
	Error     string  `json:"error,omitempty"`
}