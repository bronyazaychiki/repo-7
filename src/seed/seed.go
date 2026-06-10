package seed

import (
	"fmt"
	"log"
	"time"

	"tax-review-api/src/database"
	"tax-review-api/src/models"

	"gorm.io/gorm"
)

func RunSeed() error {
	db := database.DB

	log.Println("Starting seed data insertion...")

	if err := seedDeclarationPackages(db); err != nil {
		return err
	}

	if err := seedInvoiceSummaries(db); err != nil {
		return err
	}

	if err := seedTaxPeriods(db); err != nil {
		return err
	}

	if err := seedCaliberDescriptions(db); err != nil {
		return err
	}

	if err := seedDifferenceLists(db); err != nil {
		return err
	}

	if err := seedAttachmentMaterials(db); err != nil {
		return err
	}

	if err := seedSubmissionRecords(db); err != nil {
		return err
	}

	if err := seedProcessRecords(db); err != nil {
		return err
	}

	if err := seedExceptionEvents(db); err != nil {
		return err
	}

	if err := seedOperationHistories(db); err != nil {
		return err
	}

	log.Println("Seed data insertion completed successfully")
	return nil
}

func seedDeclarationPackages(db *gorm.DB) error {
	packages := []models.DeclarationPackage{
		{Code: "PKG-2024-001", Name: "2024年第一季度增值税申报资料包", Status: models.StatusDraft, Owner: "张三", Period: "2024-Q1", Remark: "初始创建"},
		{Code: "PKG-2024-002", Name: "2024年第一季度企业所得税申报资料包", Status: models.StatusCollecting, Owner: "李四", Period: "2024-Q1", Remark: "正在收集附件"},
		{Code: "PKG-2024-003", Name: "2024年第二季度增值税申报资料包", Status: models.StatusReviewing, Owner: "王五", Period: "2024-Q2", Remark: "进入复核阶段"},
		{Code: "PKG-2024-004", Name: "2024年第二季度企业所得税申报资料包", Status: models.StatusCaliberCheck, Owner: "赵六", Period: "2024-Q2", Remark: "口径核对中"},
		{Code: "PKG-2024-005", Name: "2024年第三季度增值税申报资料包", Status: models.StatusPending, Owner: "张三", Period: "2024-Q3", Remark: "待最终确认"},
		{Code: "PKG-2024-006", Name: "2024年第三季度企业所得税申报资料包", Status: models.StatusClosed, Owner: "李四", Period: "2024-Q3", Remark: "已完成关闭"},
		{Code: "PKG-2023-001", Name: "2023年年度增值税申报资料包", Status: models.StatusArchived, Owner: "王五", Period: "2023-Annual", Remark: "已归档"},
		{Code: "PKG-2023-002", Name: "2023年年度企业所得税申报资料包", Status: models.StatusArchived, Owner: "赵六", Period: "2023-Annual", Remark: "已归档"},
	}

	for _, pkg := range packages {
		if err := db.Create(&pkg).Error; err != nil {
			return fmt.Errorf("failed to create declaration package %s: %v", pkg.Code, err)
		}
	}
	log.Printf("Created %d declaration packages", len(packages))
	return nil
}

func seedInvoiceSummaries(db *gorm.DB) error {
	var pkg1, pkg2, pkg3, pkg4 models.DeclarationPackage
	db.Where("code = ?", "PKG-2024-001").First(&pkg1)
	db.Where("code = ?", "PKG-2024-002").First(&pkg2)
	db.Where("code = ?", "PKG-2024-003").First(&pkg3)
	db.Where("code = ?", "PKG-2024-004").First(&pkg4)

	invoices := []models.InvoiceSummary{
		{Code: "INV-2024-001", Name: "销项发票汇总-2024Q1", Status: models.InvoiceStatusDraft, Owner: "张三", OutputSummary: "销项发票100张，总额500万元", InputSummary: "进项发票80张，总额400万元", TotalAmount: 1000000, PackageID: &pkg1.ID},
		{Code: "INV-2024-002", Name: "销项发票汇总-2024Q1-企业所得税", Status: models.InvoiceStatusPending, Owner: "李四", OutputSummary: "销项发票120张，总额600万元", InputSummary: "进项发票90张，总额450万元", TotalAmount: 1500000, PackageID: &pkg2.ID},
		{Code: "INV-2024-003", Name: "销项发票汇总-2024Q2", Status: models.InvoiceStatusVerified, Owner: "王五", OutputSummary: "销项发票150张，总额750万元", InputSummary: "进项发票100张，总额500万元", TotalAmount: 2500000, PackageID: &pkg3.ID},
		{Code: "INV-2024-004", Name: "销项发票汇总-2024Q2-企业所得税", Status: models.InvoiceStatusCompleted, Owner: "赵六", OutputSummary: "销项发票180张，总额900万元", InputSummary: "进项发票120张，总额600万元", TotalAmount: 3000000, PackageID: &pkg4.ID},
		{Code: "INV-2024-005", Name: "销项发票汇总-2024Q3", Status: models.InvoiceStatusDraft, Owner: "张三", OutputSummary: "销项发票200张，总额1000万元", InputSummary: "进项发票150张，总额750万元", TotalAmount: 2500000},
		{Code: "INV-2024-006", Name: "销项发票汇总-2024Q3-企业所得税", Status: models.InvoiceStatusPending, Owner: "李四", OutputSummary: "销项发票220张，总额1100万元", InputSummary: "进项发票160张，总额800万元", TotalAmount: 3000000},
	}

	for _, inv := range invoices {
		if err := db.Create(&inv).Error; err != nil {
			return fmt.Errorf("failed to create invoice summary %s: %v", inv.Code, err)
		}
	}
	log.Printf("Created %d invoice summaries", len(invoices))
	return nil
}

func seedTaxPeriods(db *gorm.DB) error {
	now := time.Now()

	periods := []models.TaxPeriod{
		{Code: "TP-2024-Q1", Name: "2024年第一季度纳税期间", Status: models.TaxPeriodStatusOpen, Owner: "张三", PeriodStart: now.AddDate(0, -3, 0), PeriodEnd: now, InputList: "进项清单Q1", Remark: "正常开放"},
		{Code: "TP-2024-Q2", Name: "2024年第二季度纳税期间", Status: models.TaxPeriodStatusOccupied, Owner: "李四", PeriodStart: now.AddDate(0, -6, 0), PeriodEnd: now.AddDate(0, -3, 0), InputList: "进项清单Q2", Remark: "资源占用中", ResourceLock: true},
		{Code: "TP-2024-Q3", Name: "2024年第三季度纳税期间", Status: models.TaxPeriodStatusOpen, Owner: "王五", PeriodStart: now.AddDate(0, -9, 0), PeriodEnd: now.AddDate(0, -6, 0), InputList: "进项清单Q3", Remark: "正常开放"},
		{Code: "TP-2024-Q4", Name: "2024年第四季度纳税期间", Status: models.TaxPeriodStatusClosed, Owner: "赵六", PeriodStart: now.AddDate(0, -12, 0), PeriodEnd: now.AddDate(0, -9, 0), InputList: "进项清单Q4", Remark: "已关闭"},
		{Code: "TP-2023-Annual", Name: "2023年年度纳税期间", Status: models.TaxPeriodStatusClosed, Owner: "张三", PeriodStart: now.AddDate(-1, 0, 0), PeriodEnd: now, InputList: "进项清单年度", Remark: "年度汇总已关闭"},
	}

	for _, period := range periods {
		if err := db.Create(&period).Error; err != nil {
			return fmt.Errorf("failed to create tax period %s: %v", period.Code, err)
		}
	}
	log.Printf("Created %d tax periods", len(periods))
	return nil
}

func seedCaliberDescriptions(db *gorm.DB) error {
	var pkg1, pkg2, pkg3 models.DeclarationPackage
	var tp1, tp2 models.TaxPeriod
	db.Where("code = ?", "PKG-2024-001").First(&pkg1)
	db.Where("code = ?", "PKG-2024-002").First(&pkg2)
	db.Where("code = ?", "PKG-2024-003").First(&pkg3)
	db.Where("code = ?", "TP-2024-Q1").First(&tp1)
	db.Where("code = ?", "TP-2024-Q2").First(&tp2)

	calibers := []models.CaliberDescription{
		{Code: "CAL-2024-001", Name: "增值税口径说明-2024Q1", Status: models.CaliberStatusDraft, Owner: "张三", CaliberContent: "增值税税率13%，进项抵扣规则说明", MatchRule: "税率匹配", PackageID: &pkg1.ID, PeriodID: &tp1.ID},
		{Code: "CAL-2024-002", Name: "企业所得税口径说明-2024Q1", Status: models.CaliberStatusPending, Owner: "李四", CaliberContent: "企业所得税税率25%，优惠政策说明", MatchRule: "税率匹配", PackageID: &pkg2.ID, PeriodID: &tp1.ID},
		{Code: "CAL-2024-003", Name: "增值税口径说明-2024Q2", Status: models.CaliberStatusVerified, Owner: "王五", CaliberContent: "增值税税率13%，进项抵扣规则说明", MatchRule: "税率匹配", PackageID: &pkg3.ID, PeriodID: &tp2.ID},
		{Code: "CAL-2024-004", Name: "企业所得税口径说明-2024Q2", Status: models.CaliberStatusCompleted, Owner: "赵六", CaliberContent: "企业所得税税率25%，优惠政策说明", MatchRule: "税率匹配", PeriodID: &tp2.ID},
		{Code: "CAL-2024-005", Name: "增值税口径说明-2024Q3", Status: models.CaliberStatusDraft, Owner: "张三", CaliberContent: "增值税税率13%，进项抵扣规则说明", MatchRule: "税率匹配"},
		{Code: "CAL-2024-006", Name: "企业所得税口径说明-2024Q3", Status: models.CaliberStatusPending, Owner: "李四", CaliberContent: "企业所得税税率25%，优惠政策说明", MatchRule: "税率匹配"},
	}

	for _, caliber := range calibers {
		if err := db.Create(&caliber).Error; err != nil {
			return fmt.Errorf("failed to create caliber description %s: %v", caliber.Code, err)
		}
	}
	log.Printf("Created %d caliber descriptions", len(calibers))
	return nil
}

func seedDifferenceLists(db *gorm.DB) error {
	var pkg1, pkg2, pkg3 models.DeclarationPackage
	db.Where("code = ?", "PKG-2024-001").First(&pkg1)
	db.Where("code = ?", "PKG-2024-002").First(&pkg2)
	db.Where("code = ?", "PKG-2024-003").First(&pkg3)

	now := time.Now()
	resolvedTime := now.Add(-24 * time.Hour)

	diffs := []models.DifferenceList{
		{Code: "DIFF-2024-001", Name: "增值税申报差异-金额不符", Status: models.DifferenceStatusOpen, Owner: "张三", DifferenceType: "金额差异", DifferenceValue: 50000, CloseType: models.CloseTypeNormal, AttachmentPack: "附件包A", PackageID: &pkg1.ID},
		{Code: "DIFF-2024-002", Name: "企业所得税申报差异-税率不符", Status: models.DifferenceStatusReviewing, Owner: "李四", DifferenceType: "税率差异", DifferenceValue: 0, CloseType: models.CloseTypeNormal, AttachmentPack: "附件包B", PackageID: &pkg2.ID},
		{Code: "DIFF-2024-003", Name: "增值税申报差异-进项抵扣", Status: models.DifferenceStatusResolved, Owner: "王五", DifferenceType: "抵扣差异", DifferenceValue: 30000, CloseType: models.CloseTypeNormal, AttachmentPack: "附件包C", PackageID: &pkg3.ID, ResolvedAt: &resolvedTime},
		{Code: "DIFF-2024-004", Name: "企业所得税申报差异-优惠政策", Status: models.DifferenceStatusClosed, Owner: "赵六", DifferenceType: "政策差异", DifferenceValue: 0, CloseType: models.CloseTypeAbnormal, AttachmentPack: "附件包D", PackageID: &pkg1.ID, ResolvedAt: &resolvedTime},
		{Code: "DIFF-2024-005", Name: "增值税申报差异-发票缺失", Status: models.DifferenceStatusClosed, Owner: "张三", DifferenceType: "发票缺失", DifferenceValue: 10000, CloseType: models.CloseTypeTimeout, AttachmentPack: "附件包E", PackageID: &pkg2.ID, ResolvedAt: &resolvedTime},
		{Code: "DIFF-2024-006", Name: "企业所得税申报差异-人工调整", Status: models.DifferenceStatusClosed, Owner: "李四", DifferenceType: "人工调整", DifferenceValue: 0, CloseType: models.CloseTypeManual, AttachmentPack: "附件包F", PackageID: &pkg3.ID, ResolvedAt: &resolvedTime},
	}

	for _, diff := range diffs {
		if err := db.Create(&diff).Error; err != nil {
			return fmt.Errorf("failed to create difference list %s: %v", diff.Code, err)
		}
	}
	log.Printf("Created %d difference lists", len(diffs))
	return nil
}

func seedAttachmentMaterials(db *gorm.DB) error {
	var pkg1, pkg2, pkg3 models.DeclarationPackage
	db.Where("code = ?", "PKG-2024-001").First(&pkg1)
	db.Where("code = ?", "PKG-2024-002").First(&pkg2)
	db.Where("code = ?", "PKG-2024-003").First(&pkg3)

	now := time.Now()
	uploadedTime := now.Add(-48 * time.Hour)
	verifiedTime := now.Add(-24 * time.Hour)

	attachments := []models.AttachmentMaterial{
		{Code: "ATT-2024-001", Name: "增值税申报表", Status: models.AttachmentStatusVerified, Owner: "张三", Period: "2024-Q1", FilePath: "/files/vat_2024q1.pdf", FileSize: 1024000, UploadedAt: &uploadedTime, VerifiedAt: &verifiedTime, MissingHours: 0, PackageID: &pkg1.ID},
		{Code: "ATT-2024-002", Name: "企业所得税申报表", Status: models.AttachmentStatusUploaded, Owner: "李四", Period: "2024-Q1", FilePath: "/files/cit_2024q1.pdf", FileSize: 2048000, UploadedAt: &uploadedTime, MissingHours: 0, PackageID: &pkg2.ID},
		{Code: "ATT-2024-003", Name: "销项发票汇总表", Status: models.AttachmentStatusPending, Owner: "王五", Period: "2024-Q2", FilePath: "", FileSize: 0, MissingHours: 0, PackageID: &pkg3.ID},
		{Code: "ATT-2024-004", Name: "进项发票汇总表", Status: models.AttachmentStatusMissing, Owner: "赵六", Period: "2024-Q2", FilePath: "", FileSize: 0, MissingHours: 72, PackageID: &pkg3.ID},
		{Code: "ATT-2024-005", Name: "口径说明文档", Status: models.AttachmentStatusMissing, Owner: "张三", Period: "2024-Q3", FilePath: "", FileSize: 0, MissingHours: 120, PackageID: &pkg1.ID},
		{Code: "ATT-2024-006", Name: "差异清单附件", Status: models.AttachmentStatusException, Owner: "李四", Period: "2024-Q3", FilePath: "", FileSize: 0, MissingHours: 168, PackageID: &pkg2.ID},
		{Code: "ATT-2024-007", Name: "纳税期间清单", Status: models.AttachmentStatusVerified, Owner: "王五", Period: "2024-Q4", FilePath: "/files/period_2024q4.xlsx", FileSize: 512000, UploadedAt: &uploadedTime, VerifiedAt: &verifiedTime, MissingHours: 0},
		{Code: "ATT-2024-008", Name: "发票汇总附件", Status: models.AttachmentStatusUploaded, Owner: "赵六", Period: "2024-Q4", FilePath: "/files/invoice_2024q4.xlsx", FileSize: 1024000, UploadedAt: &uploadedTime, MissingHours: 0},
	}

	for _, att := range attachments {
		if err := db.Create(&att).Error; err != nil {
			return fmt.Errorf("failed to create attachment material %s: %v", att.Code, err)
		}
	}
	log.Printf("Created %d attachment materials", len(attachments))
	return nil
}

func seedSubmissionRecords(db *gorm.DB) error {
	var pkg1, pkg2, pkg3 models.DeclarationPackage
	db.Where("code = ?", "PKG-2024-001").First(&pkg1)
	db.Where("code = ?", "PKG-2024-002").First(&pkg2)
	db.Where("code = ?", "PKG-2024-003").First(&pkg3)

	now := time.Now()
	submittedTime := now.Add(-48 * time.Hour)

	records := []models.SubmissionRecord{
		{Code: "SUB-2024-001", Name: "增值税申报提交记录", Status: models.SubmissionStatusDraft, Owner: "张三", OutputSummary: "销项汇总待提交", PackageID: &pkg1.ID},
		{Code: "SUB-2024-002", Name: "企业所得税申报提交记录", Status: models.SubmissionStatusSubmitted, Owner: "李四", OutputSummary: "销项汇总已提交", SubmittedAt: &submittedTime, PackageID: &pkg2.ID},
		{Code: "SUB-2024-003", Name: "增值税申报提交记录-Q2", Status: models.SubmissionStatusAccepted, Owner: "王五", OutputSummary: "销项汇总已接受", SubmittedAt: &submittedTime, PackageID: &pkg3.ID},
		{Code: "SUB-2024-004", Name: "企业所得税申报提交记录-Q2", Status: models.SubmissionStatusRejected, Owner: "赵六", OutputSummary: "销项汇总被拒绝", SubmittedAt: &submittedTime, Remark: "数据不完整", PackageID: &pkg1.ID},
		{Code: "SUB-2024-005", Name: "增值税申报提交记录-Q3", Status: models.SubmissionStatusDraft, Owner: "张三", OutputSummary: "销项汇总待提交"},
		{Code: "SUB-2024-006", Name: "企业所得税申报提交记录-Q3", Status: models.SubmissionStatusSubmitted, Owner: "李四", OutputSummary: "销项汇总已提交", SubmittedAt: &submittedTime},
	}

	for _, record := range records {
		if err := db.Create(&record).Error; err != nil {
			return fmt.Errorf("failed to create submission record %s: %v", record.Code, err)
		}
	}
	log.Printf("Created %d submission records", len(records))
	return nil
}

func seedProcessRecords(db *gorm.DB) error {
	var pkg1, pkg2, pkg3 models.DeclarationPackage
	db.Where("code = ?", "PKG-2024-001").First(&pkg1)
	db.Where("code = ?", "PKG-2024-002").First(&pkg2)
	db.Where("code = ?", "PKG-2024-003").First(&pkg3)

	now := time.Now()
	completedTime := now.Add(-24 * time.Hour)

	records := []models.ProcessRecord{
		{Code: "PROC-2024-001", Name: "增值税申报处理记录", Status: models.ProcessStatusPending, Owner: "张三", InputList: "进项清单待处理", PackageID: &pkg1.ID},
		{Code: "PROC-2024-002", Name: "企业所得税申报处理记录", Status: models.ProcessStatusProcessing, Owner: "李四", InputList: "进项清单处理中", PackageID: &pkg2.ID},
		{Code: "PROC-2024-003", Name: "增值税申报处理记录-Q2", Status: models.ProcessStatusCompleted, Owner: "王五", InputList: "进项清单已完成", ProcessResult: "处理成功", CompletedAt: &completedTime, PackageID: &pkg3.ID},
		{Code: "PROC-2024-004", Name: "企业所得税申报处理记录-Q2", Status: models.ProcessStatusFailed, Owner: "赵六", InputList: "进项清单失败", ProcessResult: "处理失败：数据异常", PackageID: &pkg1.ID},
		{Code: "PROC-2024-005", Name: "增值税申报处理记录-Q3", Status: models.ProcessStatusPending, Owner: "张三", InputList: "进项清单待处理"},
		{Code: "PROC-2024-006", Name: "企业所得税申报处理记录-Q3", Status: models.ProcessStatusProcessing, Owner: "李四", InputList: "进项清单处理中"},
	}

	for _, record := range records {
		if err := db.Create(&record).Error; err != nil {
			return fmt.Errorf("failed to create process record %s: %v", record.Code, err)
		}
	}
	log.Printf("Created %d process records", len(records))
	return nil
}

func seedExceptionEvents(db *gorm.DB) error {
	var pkg1, pkg2, pkg3 models.DeclarationPackage
	var att4, att5, att6 models.AttachmentMaterial
	db.Where("code = ?", "PKG-2024-001").First(&pkg1)
	db.Where("code = ?", "PKG-2024-002").First(&pkg2)
	db.Where("code = ?", "PKG-2024-003").First(&pkg3)
	db.Where("code = ?", "ATT-2024-004").First(&att4)
	db.Where("code = ?", "ATT-2024-005").First(&att5)
	db.Where("code = ?", "ATT-2024-006").First(&att6)

	now := time.Now()
	resolvedTime := now.Add(-12 * time.Hour)

	events := []models.ExceptionEvent{
		{Code: "EXC-2024-001", Name: "附件缺失异常-进项发票汇总表", Status: models.ExceptionStatusOpen, Owner: "张三", EventType: models.ExceptionTypeAttachmentMissing, Priority: models.PriorityHigh, RiskLevel: 3, RiskExplanation: "附件缺失超过72小时，生成高优先级异常", PackageID: &pkg3.ID, AttachmentID: &att4.ID},
		{Code: "EXC-2024-002", Name: "附件缺失异常-口径说明文档", Status: models.ExceptionStatusHandling, Owner: "李四", EventType: models.ExceptionTypeAttachmentMissing, Priority: models.PriorityCritical, RiskLevel: 4, RiskExplanation: "附件缺失超过120小时，严重超标", PackageID: &pkg1.ID, AttachmentID: &att5.ID},
		{Code: "EXC-2024-003", Name: "期间错配异常-增值税口径", Status: models.ExceptionStatusOpen, Owner: "王五", EventType: models.ExceptionTypePeriodMismatch, Priority: models.PriorityHigh, RiskLevel: 3, RiskExplanation: "期间错配可能导致税务申报错误", PackageID: &pkg2.ID},
		{Code: "EXC-2024-004", Name: "口径不一致异常-企业所得税", Status: models.ExceptionStatusResolved, Owner: "赵六", EventType: models.ExceptionTypeCaliberInconsistent, Priority: models.PriorityMedium, RiskLevel: 2, RiskExplanation: "口径说明与申报数据不一致", ResolvedAt: &resolvedTime, PackageID: &pkg1.ID},
		{Code: "EXC-2024-005", Name: "资源冲突异常-纳税期间", Status: models.ExceptionStatusClosed, Owner: "张三", EventType: models.ExceptionTypeResourceConflict, Priority: models.PriorityLow, RiskLevel: 1, RiskExplanation: "纳税期间资源占用冲突已解决", ResolvedAt: &resolvedTime, PackageID: &pkg2.ID},
		{Code: "EXC-2024-006", Name: "数据异常-发票汇总", Status: models.ExceptionStatusOpen, Owner: "李四", EventType: models.ExceptionTypeDataAnomaly, Priority: models.PriorityMedium, RiskLevel: 2, RiskExplanation: "发票汇总数据存在异常", PackageID: &pkg3.ID, AttachmentID: &att6.ID},
		{Code: "EXC-2024-007", Name: "附件缺失异常-差异清单", Status: models.ExceptionStatusOpen, Owner: "王五", EventType: models.ExceptionTypeAttachmentMissing, Priority: models.PriorityHigh, RiskLevel: 3, RiskExplanation: "差异清单附件缺失超过168小时", PackageID: &pkg2.ID, AttachmentID: &att6.ID},
		{Code: "EXC-2024-008", Name: "口径不一致异常-增值税", Status: models.ExceptionStatusHandling, Owner: "赵六", EventType: models.ExceptionTypeCaliberInconsistent, Priority: models.PriorityMedium, RiskLevel: 2, RiskExplanation: "口径说明与申报数据不一致", PackageID: &pkg3.ID},
	}

	for _, event := range events {
		if err := db.Create(&event).Error; err != nil {
			return fmt.Errorf("failed to create exception event %s: %v", event.Code, err)
		}
	}
	log.Printf("Created %d exception events", len(events))
	return nil
}

func seedOperationHistories(db *gorm.DB) error {
	var pkg1, pkg2 models.DeclarationPackage
	var diff1, diff2 models.DifferenceList
	var exc1, exc2 models.ExceptionEvent
	db.Where("code = ?", "PKG-2024-001").First(&pkg1)
	db.Where("code = ?", "PKG-2024-002").First(&pkg2)
	db.Where("code = ?", "DIFF-2024-001").First(&diff1)
	db.Where("code = ?", "DIFF-2024-002").First(&diff2)
	db.Where("code = ?", "EXC-2024-001").First(&exc1)
	db.Where("code = ?", "EXC-2024-002").First(&exc2)

	histories := []models.OperationHistory{
		{Entity: "declaration_package", EntityID: pkg1.ID, Action: "create", FromStatus: "", ToStatus: "draft", Operator: "张三", Remark: "创建申报资料包"},
		{Entity: "declaration_package", EntityID: pkg1.ID, Action: "status_transition", FromStatus: "draft", ToStatus: "collecting", Operator: "张三", Remark: "开始收集附件"},
		{Entity: "declaration_package", EntityID: pkg2.ID, Action: "create", FromStatus: "", ToStatus: "draft", Operator: "李四", Remark: "创建申报资料包"},
		{Entity: "declaration_package", EntityID: pkg2.ID, Action: "status_transition", FromStatus: "draft", ToStatus: "collecting", Operator: "李四", Remark: "开始收集附件"},
		{Entity: "difference_list", EntityID: diff1.ID, Action: "create", FromStatus: "", ToStatus: "open", Operator: "张三", Remark: "创建差异清单"},
		{Entity: "difference_list", EntityID: diff2.ID, Action: "create", FromStatus: "", ToStatus: "open", Operator: "李四", Remark: "创建差异清单"},
		{Entity: "difference_list", EntityID: diff2.ID, Action: "status_transition", FromStatus: "open", ToStatus: "reviewing", Operator: "李四", Remark: "开始复核差异"},
		{Entity: "exception_event", EntityID: exc1.ID, Action: "create", FromStatus: "", ToStatus: "open", Operator: "张三", Remark: "创建异常事件"},
		{Entity: "exception_event", EntityID: exc2.ID, Action: "create", FromStatus: "", ToStatus: "open", Operator: "李四", Remark: "创建异常事件"},
		{Entity: "exception_event", EntityID: exc2.ID, Action: "start_handling", FromStatus: "open", ToStatus: "handling", Operator: "李四", Remark: "开始处理异常"},
	}

	for _, history := range histories {
		if err := db.Create(&history).Error; err != nil {
			return fmt.Errorf("failed to create operation history: %v", err)
		}
	}
	log.Printf("Created %d operation histories", len(histories))
	return nil
}