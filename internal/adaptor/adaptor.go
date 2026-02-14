package adaptor

import "project-app-ecommerce-golang-tim-ubuntu/internal/usecase"

// Adaptor holds all adaptor dependencies
type Adaptor struct {
	Health         *HealthHandler
	Staff          *StaffHandler
	Category       *CategoryHandler
	DashboardAdmin *DashboardAdminHandler
}

// NewAdaptor creates a new adaptor instance with all dependencies
func NewAdaptor(usecases usecase.UseCase) Adaptor {
	return Adaptor{
		Health:         NewHealthHandler(),
		Staff:          NewStaffHandler(usecases.StaffUseCase),
		Category:       NewCategoryHandler(usecases.CategoryUsecase),
		DashboardAdmin: NewDashboardAdminHandler(usecases.DashboardAdminUseCase),
	}
}
