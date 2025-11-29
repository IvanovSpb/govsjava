// ...
	// Инициализация MinIO клиента
	// ...

	var integrationService *services.IntegrationService
	if minioClient != nil {
		integrationService = services.NewIntegrationService(minioClient, minioBucket)
	}

	// userHandler теперь будет получать integrationService
	userHandler := handlers.NewUserHandler(userService, integrationService)

	var integrationHandler *handlers.IntegrationHandler
	if integrationService != nil {
		integrationHandler = handlers.NewIntegrationHandler(integrationService)
	}
// ...