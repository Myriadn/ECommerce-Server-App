package entity

// GetAllEntities returns all entities for auto-migration
func GetAllEntities() []any {
	return []any{
		&Role{},
		&User{},
		&Session{},
		&PasswordResetToken{},
		&Address{},
		&Category{},
		&Product{},
		&ProductVariant{},
		&ProductImage{},
		&ProductReview{},
		&InventoryLog{},
		&Wishlist{},
		&Cart{},
		&Promotion{},
		&PromotionProduct{},
		&Banner{},
		&Order{},
		&OrderItem{},
		&ActivityLog{},
	}
}
