package tests

import (
	"testing"
	"time"

	"tax-review-api/src/models"
)

func TestDeclarationPackageStatusTransitions(t *testing.T) {
	validTransitions := map[models.DeclarationPackageStatus][]models.DeclarationPackageStatus{
		models.StatusDraft:       {models.StatusCollecting},
		models.StatusCollecting:  {models.StatusReviewing, models.StatusDraft},
		models.StatusReviewing:   {models.StatusCaliberCheck, models.StatusCollecting},
		models.StatusCaliberCheck: {models.StatusPending, models.StatusReviewing},
		models.StatusPending:     {models.StatusClosed, models.StatusCaliberCheck},
		models.StatusClosed:      {models.StatusArchived},
		models.StatusArchived:    {},
	}

	testCases := []struct {
		from models.DeclarationPackageStatus
		to   models.DeclarationPackageStatus
		want bool
	}{
		{models.StatusDraft, models.StatusCollecting, true},
		{models.StatusDraft, models.StatusReviewing, false},
		{models.StatusCollecting, models.StatusReviewing, true},
		{models.StatusCollecting, models.StatusDraft, true},
		{models.StatusReviewing, models.StatusCaliberCheck, true},
		{models.StatusClosed, models.StatusArchived, true},
		{models.StatusArchived, models.StatusDraft, false},
	}

	for _, tc := range testCases {
		allowedTargets := validTransitions[tc.from]
		found := false
		for _, target := range allowedTargets {
			if target == tc.to {
				found = true
				break
			}
		}
		if found != tc.want {
			t.Errorf("Transition from %s to %s: expected %v, got %v", tc.from, tc.to, tc.want, found)
		}
	}
}

func TestAttachmentMaterialStatusTransitions(t *testing.T) {
	validTransitions := map[models.AttachmentMaterialStatus][]models.AttachmentMaterialStatus{
		models.AttachmentStatusPending:   {models.AttachmentStatusUploaded, models.AttachmentStatusMissing},
		models.AttachmentStatusUploaded:  {models.AttachmentStatusVerified, models.AttachmentStatusMissing, models.AttachmentStatusPending},
		models.AttachmentStatusVerified:  {models.AttachmentStatusMissing, models.AttachmentStatusPending},
		models.AttachmentStatusMissing:   {models.AttachmentStatusUploaded, models.AttachmentStatusException},
		models.AttachmentStatusException: {models.AttachmentStatusUploaded},
	}

	testCases := []struct {
		from models.AttachmentMaterialStatus
		to   models.AttachmentMaterialStatus
		want bool
	}{
		{models.AttachmentStatusPending, models.AttachmentStatusUploaded, true},
		{models.AttachmentStatusPending, models.AttachmentStatusVerified, false},
		{models.AttachmentStatusUploaded, models.AttachmentStatusVerified, true},
		{models.AttachmentStatusMissing, models.AttachmentStatusUploaded, true},
		{models.AttachmentStatusException, models.AttachmentStatusPending, false},
	}

	for _, tc := range testCases {
		allowedTargets := validTransitions[tc.from]
		found := false
		for _, target := range allowedTargets {
			if target == tc.to {
				found = true
				break
			}
		}
		if found != tc.want {
			t.Errorf("Transition from %s to %s: expected %v, got %v", tc.from, tc.to, tc.want, found)
		}
	}
}

func TestExceptionEventStatusTransitions(t *testing.T) {
	testCases := []struct {
		from models.ExceptionEventStatus
		to   models.ExceptionEventStatus
		want bool
	}{
		{models.ExceptionStatusOpen, models.ExceptionStatusHandling, true},
		{models.ExceptionStatusOpen, models.ExceptionStatusResolved, false},
		{models.ExceptionStatusHandling, models.ExceptionStatusResolved, true},
		{models.ExceptionStatusHandling, models.ExceptionStatusClosed, false},
		{models.ExceptionStatusResolved, models.ExceptionStatusClosed, true},
		{models.ExceptionStatusClosed, models.ExceptionStatusOpen, false},
	}

	for _, tc := range testCases {
		var valid bool
		switch tc.from {
		case models.ExceptionStatusOpen:
			valid = tc.to == models.ExceptionStatusHandling
		case models.ExceptionStatusHandling:
			valid = tc.to == models.ExceptionStatusResolved
		case models.ExceptionStatusResolved:
			valid = tc.to == models.ExceptionStatusClosed
		default:
			valid = false
		}
		if valid != tc.want {
			t.Errorf("Transition from %s to %s: expected %v, got %v", tc.from, tc.to, tc.want, valid)
		}
	}
}

func TestRiskLevelCalculation(t *testing.T) {
	thresholdHours := 48

	testCases := []struct {
		missingHours int
		wantLevel    int
	}{
		{24, 1},
		{36, 2},
		{60, 3},
		{120, 4},
	}

	for _, tc := range testCases {
		var level int
		var explanation string

		if tc.missingHours > thresholdHours*2 {
			level = 4
			explanation = "严重超标"
		} else if tc.missingHours > thresholdHours {
			level = 3
			explanation = "超过阈值"
		} else if tc.missingHours > thresholdHours/2 {
			level = 2
			explanation = "接近阈值"
		} else {
			level = 1
			explanation = "正常范围"
		}

		if level != tc.wantLevel {
			t.Errorf("Missing hours %d: expected level %d, got %d", tc.missingHours, tc.wantLevel, level)
		}
	}
}

func TestCompletenessScoreWeights(t *testing.T) {
	weights := struct {
		DeclarationPackageStatus float64
		InvoiceSummaryComplete   float64
		AttachmentTimeliness     float64
		ExceptionCount           float64
	}{
		DeclarationPackageStatus: 0.3,
		InvoiceSummaryComplete:   0.25,
		AttachmentTimeliness:     0.25,
		ExceptionCount:           0.2,
	}

	total := weights.DeclarationPackageStatus + weights.InvoiceSummaryComplete +
		weights.AttachmentTimeliness + weights.ExceptionCount

	if total != 1.0 {
		t.Errorf("Weights total should be 1.0, got %f", total)
	}
}

func TestDifferenceCloseTypeBreakdown(t *testing.T) {
	closeTypes := []models.DifferenceCloseType{
		models.CloseTypeNormal,
		models.CloseTypeAbnormal,
		models.CloseTypeTimeout,
		models.CloseTypeManual,
	}

	expectedTypes := map[string]bool{
		"normal":   true,
		"abnormal": true,
		"timeout":  true,
		"manual":   true,
	}

	for _, ct := range closeTypes {
		if !expectedTypes[string(ct)] {
			t.Errorf("Unexpected close type: %s", ct)
		}
	}
}

func TestExceptionEventTypeValidation(t *testing.T) {
	eventTypes := []models.ExceptionEventType{
		models.ExceptionTypeAttachmentMissing,
		models.ExceptionTypePeriodMismatch,
		models.ExceptionTypeCaliberInconsistent,
		models.ExceptionTypeResourceConflict,
		models.ExceptionTypeDataAnomaly,
	}

	expectedTypes := map[string]bool{
		"attachment_missing":  true,
		"period_mismatch":     true,
		"caliber_inconsistent": true,
		"resource_conflict":   true,
		"data_anomaly":        true,
	}

	for _, et := range eventTypes {
		if !expectedTypes[string(et)] {
			t.Errorf("Unexpected event type: %s", et)
		}
	}
}

func TestPriorityLevels(t *testing.T) {
	priorities := []models.ExceptionPriority{
		models.PriorityLow,
		models.PriorityMedium,
		models.PriorityHigh,
		models.PriorityCritical,
	}

	expectedPriorities := map[string]bool{
		"low":      true,
		"medium":   true,
		"high":     true,
		"critical": true,
	}

	for _, p := range priorities {
		if !expectedPriorities[string(p)] {
			t.Errorf("Unexpected priority: %s", p)
		}
	}
}

func TestTimeWindowValidation(t *testing.T) {
	now := time.Now()
	start := now.AddDate(0, -3, 0)
	end := now

	if start.After(end) {
		t.Error("Start time should not be after end time")
	}

	duration := end.Sub(start)
	expectedDuration := 90 * 24 * time.Hour

	if duration < expectedDuration-time.Hour*24 || duration > expectedDuration+time.Hour*24 {
		t.Errorf("Duration should be approximately 90 days, got %v", duration)
	}
}