package models

import (
	"time"

	"gorm.io/gorm"
)

type BaseEntity struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type DeclarationPackageStatus string

const (
	StatusDraft       DeclarationPackageStatus = "draft"
	StatusCollecting  DeclarationPackageStatus = "collecting"
	StatusReviewing   DeclarationPackageStatus = "reviewing"
	StatusCaliberCheck DeclarationPackageStatus = "caliber_check"
	StatusPending     DeclarationPackageStatus = "pending"
	StatusClosed      DeclarationPackageStatus = "closed"
	StatusArchived    DeclarationPackageStatus = "archived"
)

type DeclarationPackage struct {
	BaseEntity
	Code        string                   `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Name        string                   `gorm:"size:200;not null" json:"name"`
	Status      DeclarationPackageStatus `gorm:"size:50;not null;default:'draft'" json:"status"`
	Owner       string                   `gorm:"size:100;not null" json:"owner"`
	Period      string                   `gorm:"size:20;not null" json:"period"`
	Remark      string                   `gorm:"size:500" json:"remark"`
	Attachments []AttachmentMaterial     `gorm:"foreignKey:PackageID" json:"attachments,omitempty"`
}

func (DeclarationPackage) TableName() string {
	return "declaration_packages"
}

type InvoiceSummaryStatus string

const (
	InvoiceStatusDraft     InvoiceSummaryStatus = "draft"
	InvoiceStatusPending   InvoiceSummaryStatus = "pending"
	InvoiceStatusVerified  InvoiceSummaryStatus = "verified"
	InvoiceStatusCompleted InvoiceSummaryStatus = "completed"
)

type InvoiceSummary struct {
	BaseEntity
	Code           string               `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Name           string               `gorm:"size:200;not null" json:"name"`
	Status         InvoiceSummaryStatus `gorm:"size:50;not null;default:'draft'" json:"status"`
	Owner          string               `gorm:"size:100;not null" json:"owner"`
	OutputSummary  string               `gorm:"type:text" json:"output_summary"`
	InputSummary   string               `gorm:"type:text" json:"input_summary"`
	TotalAmount    float64              `gorm:"default:0" json:"total_amount"`
	Remark         string               `gorm:"size:500" json:"remark"`
	PackageID      *uint                `json:"package_id"`
}

func (InvoiceSummary) TableName() string {
	return "invoice_summaries"
}

type TaxPeriodStatus string

const (
	TaxPeriodStatusOpen     TaxPeriodStatus = "open"
	TaxPeriodStatusOccupied TaxPeriodStatus = "occupied"
	TaxPeriodStatusClosed   TaxPeriodStatus = "closed"
)

type TaxPeriod struct {
	BaseEntity
	Code          string          `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Name          string          `gorm:"size:200;not null" json:"name"`
	Status        TaxPeriodStatus `gorm:"size:50;not null;default:'open'" json:"status"`
	Owner         string          `gorm:"size:100;not null" json:"owner"`
	PeriodStart   time.Time       `json:"period_start"`
	PeriodEnd     time.Time       `json:"period_end"`
	InputList     string          `gorm:"type:text" json:"input_list"`
	Remark        string          `gorm:"size:500" json:"remark"`
	ResourceLock  bool            `gorm:"default:false" json:"resource_lock"`
}

func (TaxPeriod) TableName() string {
	return "tax_periods"
}

type CaliberDescriptionStatus string

const (
	CaliberStatusDraft     CaliberDescriptionStatus = "draft"
	CaliberStatusPending   CaliberDescriptionStatus = "pending"
	CaliberStatusVerified  CaliberDescriptionStatus = "verified"
	CaliberStatusCompleted CaliberDescriptionStatus = "completed"
)

type CaliberDescription struct {
	BaseEntity
	Code            string                    `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Name            string                    `gorm:"size:200;not null" json:"name"`
	Status          CaliberDescriptionStatus  `gorm:"size:50;not null;default:'draft'" json:"status"`
	Owner           string                    `gorm:"size:100;not null" json:"owner"`
	CaliberContent  string                    `gorm:"type:text" json:"caliber_content"`
	MatchRule       string                    `gorm:"size:200" json:"match_rule"`
	Remark          string                    `gorm:"size:500" json:"remark"`
	PackageID       *uint                     `json:"package_id"`
	PeriodID        *uint                     `json:"period_id"`
}

func (CaliberDescription) TableName() string {
	return "caliber_descriptions"
}

type DifferenceListStatus string

const (
	DifferenceStatusOpen      DifferenceListStatus = "open"
	DifferenceStatusReviewing DifferenceListStatus = "reviewing"
	DifferenceStatusResolved  DifferenceListStatus = "resolved"
	DifferenceStatusClosed    DifferenceListStatus = "closed"
)

type DifferenceCloseType string

const (
	CloseTypeNormal   DifferenceCloseType = "normal"
	CloseTypeAbnormal DifferenceCloseType = "abnormal"
	CloseTypeTimeout  DifferenceCloseType = "timeout"
	CloseTypeManual   DifferenceCloseType = "manual"
)

type DifferenceList struct {
	BaseEntity
	Code            string                `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Name            string                `gorm:"size:200;not null" json:"name"`
	Status          DifferenceListStatus  `gorm:"size:50;not null;default:'open'" json:"status"`
	Owner           string                `gorm:"size:100;not null" json:"owner"`
	DifferenceType  string                `gorm:"size:100" json:"difference_type"`
	DifferenceValue float64               `gorm:"default:0" json:"difference_value"`
	CloseType       DifferenceCloseType   `gorm:"size:50;default:'normal'" json:"close_type"`
	AttachmentPack  string                `gorm:"type:text" json:"attachment_pack"`
	Remark          string                `gorm:"size:500" json:"remark"`
	PackageID       *uint                 `json:"package_id"`
	ResolvedAt      *time.Time            `json:"resolved_at"`
}

func (DifferenceList) TableName() string {
	return "difference_lists"
}

type AttachmentMaterialStatus string

const (
	AttachmentStatusPending   AttachmentMaterialStatus = "pending"
	AttachmentStatusUploaded  AttachmentMaterialStatus = "uploaded"
	AttachmentStatusVerified  AttachmentMaterialStatus = "verified"
	AttachmentStatusMissing   AttachmentMaterialStatus = "missing"
	AttachmentStatusException AttachmentMaterialStatus = "exception"
)

type AttachmentMaterial struct {
	BaseEntity
	Code          string                    `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Name          string                    `gorm:"size:200;not null" json:"name"`
	Status        AttachmentMaterialStatus  `gorm:"size:50;not null;default:'pending'" json:"status"`
	Owner         string                    `gorm:"size:100;not null" json:"owner"`
	Period        string                    `gorm:"size:20;not null" json:"period"`
	FilePath      string                    `gorm:"size:500" json:"file_path"`
	FileSize      int64                     `gorm:"default:0" json:"file_size"`
	UploadedAt    *time.Time                `json:"uploaded_at"`
	VerifiedAt    *time.Time                `json:"verified_at"`
	MissingHours  int                       `gorm:"default:0" json:"missing_hours"`
	Remark        string                    `gorm:"size:500" json:"remark"`
	PackageID     *uint                     `json:"package_id"`
}

func (AttachmentMaterial) TableName() string {
	return "attachment_materials"
}

type SubmissionRecordStatus string

const (
	SubmissionStatusDraft     SubmissionRecordStatus = "draft"
	SubmissionStatusSubmitted SubmissionRecordStatus = "submitted"
	SubmissionStatusAccepted  SubmissionRecordStatus = "accepted"
	SubmissionStatusRejected  SubmissionRecordStatus = "rejected"
)

type SubmissionRecord struct {
	BaseEntity
	Code           string                 `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Name           string                 `gorm:"size:200;not null" json:"name"`
	Status         SubmissionRecordStatus `gorm:"size:50;not null;default:'draft'" json:"status"`
	Owner          string                 `gorm:"size:100;not null" json:"owner"`
	OutputSummary  string                 `gorm:"type:text" json:"output_summary"`
	SubmittedAt    *time.Time             `json:"submitted_at"`
	Remark         string                 `gorm:"size:500" json:"remark"`
	PackageID      *uint                  `json:"package_id"`
}

func (SubmissionRecord) TableName() string {
	return "submission_records"
}

type ProcessRecordStatus string

const (
	ProcessStatusPending   ProcessRecordStatus = "pending"
	ProcessStatusProcessing ProcessRecordStatus = "processing"
	ProcessStatusCompleted  ProcessRecordStatus = "completed"
	ProcessStatusFailed     ProcessRecordStatus = "failed"
)

type ProcessRecord struct {
	BaseEntity
	Code          string               `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Name          string               `gorm:"size:200;not null" json:"name"`
	Status        ProcessRecordStatus  `gorm:"size:50;not null;default:'pending'" json:"status"`
	Owner         string               `gorm:"size:100;not null" json:"owner"`
	InputList     string               `gorm:"type:text" json:"input_list"`
	ProcessResult string              `gorm:"type:text" json:"process_result"`
	CompletedAt   *time.Time          `json:"completed_at"`
	Remark        string              `gorm:"size:500" json:"remark"`
	PackageID     *uint               `json:"package_id"`
}

func (ProcessRecord) TableName() string {
	return "process_records"
}

type ExceptionEventStatus string

const (
	ExceptionStatusOpen      ExceptionEventStatus = "open"
	ExceptionStatusHandling  ExceptionEventStatus = "handling"
	ExceptionStatusResolved  ExceptionEventStatus = "resolved"
	ExceptionStatusClosed    ExceptionEventStatus = "closed"
)

type ExceptionPriority string

const (
	PriorityLow      ExceptionPriority = "low"
	PriorityMedium   ExceptionPriority = "medium"
	PriorityHigh     ExceptionPriority = "high"
	PriorityCritical ExceptionPriority = "critical"
)

type ExceptionEventType string

const (
	ExceptionTypeAttachmentMissing  ExceptionEventType = "attachment_missing"
	ExceptionTypePeriodMismatch     ExceptionEventType = "period_mismatch"
	ExceptionTypeCaliberInconsistent ExceptionEventType = "caliber_inconsistent"
	ExceptionTypeResourceConflict   ExceptionEventType = "resource_conflict"
	ExceptionTypeDataAnomaly        ExceptionEventType = "data_anomaly"
)

type ExceptionEvent struct {
	BaseEntity
	Code            string                `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Name            string                `gorm:"size:200;not null" json:"name"`
	Status          ExceptionEventStatus  `gorm:"size:50;not null;default:'open'" json:"status"`
	Owner           string                `gorm:"size:100;not null" json:"owner"`
	EventType       ExceptionEventType    `gorm:"size:50;not null" json:"event_type"`
	Priority        ExceptionPriority    `gorm:"size:20;not null;default:'medium'" json:"priority"`
	CaliberNote     string               `gorm:"type:text" json:"caliber_note"`
	RiskLevel       int                  `gorm:"default:0" json:"risk_level"`
	RiskExplanation string               `gorm:"type:text" json:"risk_explanation"`
	ResolvedAt      *time.Time           `json:"resolved_at"`
	Remark          string               `gorm:"size:500" json:"remark"`
	PackageID       *uint                `json:"package_id"`
	AttachmentID    *uint                `json:"attachment_id"`
}

func (ExceptionEvent) TableName() string {
	return "exception_events"
}

type OperationHistory struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	Entity      string    `gorm:"size:50;not null" json:"entity"`
	EntityID    uint      `gorm:"not null" json:"entity_id"`
	Action      string    `gorm:"size:50;not null" json:"action"`
	FromStatus  string    `gorm:"size:50" json:"from_status"`
	ToStatus    string    `gorm:"size:50" json:"to_status"`
	Operator    string    `gorm:"size:100;not null" json:"operator"`
	Remark      string    `gorm:"size:500" json:"remark"`
}

func (OperationHistory) TableName() string {
	return "operation_histories"
}

type ImportResult struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	FileName    string    `gorm:"size:200;not null" json:"file_name"`
	TotalRows   int       `gorm:"default:0" json:"total_rows"`
	SuccessRows int       `gorm:"default:0" json:"success_rows"`
	FailedRows  int       `gorm:"default:0" json:"failed_rows"`
	Errors      string    `gorm:"type:text" json:"errors"`
}

func (ImportResult) TableName() string {
	return "import_results"
}