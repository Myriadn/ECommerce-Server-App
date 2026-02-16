package adaptor

import "project-app-ecommerce-golang-tim-ubuntu/internal/usecase"

// Adaptor holds all adaptor dependencies
type Adaptor struct {
	Health          *HealthHandler
	Staff           *StaffHandler
	Category        *CategoryHandler
	Product         *ProductHandler
	ProductVariant  *ProductVariantHandler
	ProductImage    *ProductImageHandler
	Cart            *CartHandler
	DashboardAdmin  *DashboardAdminHandler
	Promotion       *PromotionHandler
	OrderHandler    *OrderHandler
	CustomerHandler *CustomerHandler
}

// NewAdaptor creates a new adaptor instance with all dependencies
func NewAdaptor(usecases usecase.UseCase) Adaptor {
	return Adaptor{
		Health:          NewHealthHandler(),
		Staff:           NewStaffHandler(usecases.StaffUseCase),
		Category:        NewCategoryHandler(usecases.CategoryUsecase),
		Product:         NewProductHandler(usecases.ProductUsecase),
		ProductVariant:  NewProductVariantHandler(usecases.ProductVariantUsecase),
		ProductImage:    NewProductImageHandler(usecases.ProductImageUsecase),
		Cart:            NewCartHandler(usecases.CartUsecase),
		DashboardAdmin:  NewDashboardAdminHandler(usecases.DashboardAdminUseCase),
		Promotion:       NewPromotionHandler(usecases.PromotionUseCase),
		OrderHandler:    NewOrderHandler(usecases.OrderUsecase),
		CustomerHandler: NewCustomerHandler(usecases.CustomerUsecase),
	}
}
