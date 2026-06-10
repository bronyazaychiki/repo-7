package router

import (
	"tax-review-api/src/database"
	"tax-review-api/src/handlers"
	"tax-review-api/src/repositories"
	"tax-review-api/src/services"

	"github.com/labstack/echo/v4"
)

func SetupRouter(e *echo.Echo) {
	db := database.DB

	declarationPackageRepo := repositories.NewDeclarationPackageRepository(db)
	invoiceSummaryRepo := repositories.NewInvoiceSummaryRepository(db)
	taxPeriodRepo := repositories.NewTaxPeriodRepository(db)
	caliberDescriptionRepo := repositories.NewCaliberDescriptionRepository(db)
	differenceListRepo := repositories.NewDifferenceListRepository(db)
	attachmentMaterialRepo := repositories.NewAttachmentMaterialRepository(db)
	submissionRecordRepo := repositories.NewSubmissionRecordRepository(db)
	processRecordRepo := repositories.NewProcessRecordRepository(db)
	exceptionEventRepo := repositories.NewExceptionEventRepository(db)
	operationHistoryRepo := repositories.NewOperationHistoryRepository(db)

	declarationPackageSvc := services.NewDeclarationPackageService(
		declarationPackageRepo,
		attachmentMaterialRepo,
		exceptionEventRepo,
		operationHistoryRepo,
		&database.Config.BusinessConfig,
	)
	invoiceSummarySvc := services.NewInvoiceSummaryService(invoiceSummaryRepo, operationHistoryRepo)
	taxPeriodSvc := services.NewTaxPeriodService(taxPeriodRepo, operationHistoryRepo)
	caliberDescriptionSvc := services.NewCaliberDescriptionService(
		caliberDescriptionRepo,
		taxPeriodRepo,
		declarationPackageRepo,
		operationHistoryRepo,
		&database.Config.BusinessConfig,
	)
	differenceListSvc := services.NewDifferenceListService(differenceListRepo, operationHistoryRepo)
	attachmentMaterialSvc := services.NewAttachmentMaterialService(
		attachmentMaterialRepo,
		declarationPackageRepo,
		exceptionEventRepo,
		operationHistoryRepo,
		&database.Config.BusinessConfig,
	)
	submissionRecordSvc := services.NewSubmissionRecordService(submissionRecordRepo, operationHistoryRepo)
	processRecordSvc := services.NewProcessRecordService(processRecordRepo, operationHistoryRepo)
	exceptionEventSvc := services.NewExceptionEventService(exceptionEventRepo, operationHistoryRepo)
	completenessSvc := services.NewCompletenessService(
		declarationPackageRepo,
		invoiceSummaryRepo,
		attachmentMaterialRepo,
		exceptionEventRepo,
		&database.Config.BusinessConfig,
	)
	statisticsSvc := services.NewStatisticsService(
		declarationPackageRepo,
		invoiceSummaryRepo,
		taxPeriodRepo,
		attachmentMaterialRepo,
		exceptionEventRepo,
		differenceListRepo,
		differenceListSvc,
	)

	declarationPackageHandler := handlers.NewDeclarationPackageHandler(declarationPackageSvc)
	invoiceSummaryHandler := handlers.NewInvoiceSummaryHandler(invoiceSummarySvc)
	taxPeriodHandler := handlers.NewTaxPeriodHandler(taxPeriodSvc)
	caliberDescriptionHandler := handlers.NewCaliberDescriptionHandler(caliberDescriptionSvc)
	differenceListHandler := handlers.NewDifferenceListHandler(differenceListSvc)
	attachmentMaterialHandler := handlers.NewAttachmentMaterialHandler(attachmentMaterialSvc)
	submissionRecordHandler := handlers.NewSubmissionRecordHandler(submissionRecordSvc)
	processRecordHandler := handlers.NewProcessRecordHandler(processRecordSvc)
	exceptionEventHandler := handlers.NewExceptionEventHandler(exceptionEventSvc)
	completenessHandler := handlers.NewCompletenessHandler(completenessSvc)
	statisticsHandler := handlers.NewStatisticsHandler(statisticsSvc)
	healthHandler := handlers.NewHealthHandler()
	archiveHandler := handlers.NewArchiveHandler(declarationPackageSvc)

	api := e.Group("/api/v1")

	declarationPackageHandler.RegisterRoutes(api.Group("/declaration-packages"))
	invoiceSummaryHandler.RegisterRoutes(api.Group("/invoice-summaries"))
	taxPeriodHandler.RegisterRoutes(api.Group("/tax-periods"))
	caliberDescriptionHandler.RegisterRoutes(api.Group("/caliber-descriptions"))
	differenceListHandler.RegisterRoutes(api.Group("/difference-lists"))
	attachmentMaterialHandler.RegisterRoutes(api.Group("/attachment-materials"))
	submissionRecordHandler.RegisterRoutes(api.Group("/submission-records"))
	processRecordHandler.RegisterRoutes(api.Group("/process-records"))
	exceptionEventHandler.RegisterRoutes(api.Group("/exception-events"))
	completenessHandler.RegisterRoutes(api.Group("/completeness"))
	statisticsHandler.RegisterRoutes(api.Group("/statistics"))
	healthHandler.RegisterRoutes(api.Group("/health"))
	archiveHandler.RegisterRoutes(api.Group("/archive"))
}