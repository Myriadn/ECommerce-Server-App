```
erDiagram
    %% ==========================================
    %% AUTHENTICATION & USER MANAGEMENT
    %% ==========================================
    ROLE ||--o{ USER : "defines_authority"
    USER ||--o{ SESSION : "has_active_sessions"
    USER ||--o{ PASSWORD_RESET_TOKEN : "requests"
    USER ||--o{ ADDRESS : "has_multiple"
    USER ||--o{ ORDER : "places"
    USER ||--o{ CART : "owns"
    USER ||--o{ WISHLIST : "saves"
    USER ||--o{ PRODUCT_REVIEW : "writes"
    USER ||--o{ ACTIVITY_LOG : "performs"

    %% ==========================================
    %% PRODUCT MANAGEMENT
    %% ==========================================
    CATEGORY ||--o{ PRODUCT : "categorizes"
    PRODUCT ||--o{ PRODUCT_VARIANT : "has_variations"
    PRODUCT ||--o{ PRODUCT_IMAGE : "display_gallery"
    PRODUCT ||--o{ PRODUCT_REVIEW : "receives"
    PRODUCT ||--o{ WISHLIST : "saved_by"
    PRODUCT ||--o{ PROMOTION_PRODUCT : "discounted_by"

    %% ==========================================
    %% INVENTORY TRACKING
    %% ==========================================
    PRODUCT_VARIANT ||--o{ INVENTORY_LOG : "tracks_stock"

    %% ==========================================
    %% ORDER PROCESSING
    %% ==========================================
    ORDER ||--o{ ORDER_ITEM : "contains"
    PRODUCT_VARIANT ||--o{ ORDER_ITEM : "is_item_in"
    ADDRESS ||--o{ ORDER : "ships_to"

    %% ==========================================
    %% PROMOTIONS & MARKETING
    %% ==========================================
    PROMOTION ||--o{ PROMOTION_PRODUCT : "applies_to"
    PROMOTION ||--o{ ORDER : "used_in"

    %% ==========================================
    %% ENTITY DEFINITIONS
    %% ==========================================

    ROLE {
        string id PK "UUID"
        string code UK "ADM, STF, CUST"
        string name
        text permissions "JSON array"
        datetime created_at
    }

    USER {
        string id PK "UUID"
        string role_id FK
        string name
        string email UK
        string password_hash
        string avatar_url
        boolean is_active "Soft Ban"
        boolean is_verified "Email verified"
        datetime last_login_at
        datetime created_at
        datetime updated_at
        datetime deleted_at "Soft Delete"
    }

    SESSION {
        string id PK "UUID"
        string user_id FK
        string token_hash UK "Hashed refresh token"
        string ip_address
        boolean is_active
        datetime expires_at
        datetime last_activity_at
        datetime created_at
    }

    PASSWORD_RESET_TOKEN {
        string id PK "UUID"
        string user_id FK
        string token_hash UK
        datetime expires_at
        boolean is_used
        datetime created_at
    }

    ADDRESS {
        string id PK "UUID"
        string user_id FK
        string label "Rumah, Kantor"
        string recipient_name
        string phone_number
        string full_address
        string city
        string province
        string postal_code
        boolean is_default
        datetime created_at
        datetime updated_at
    }

    CATEGORY {
        string id PK "UUID"
        string name
        string slug UK
        string icon_url
        string description
        int sequence
        boolean is_active
        datetime created_at
    }

    PRODUCT {
        string id PK "UUID"
        string category_id FK
        string name
        string slug UK
        text description
        decimal base_price
        decimal weight
        boolean is_published
        boolean is_featured "Admin recommendation"
        int total_sold "Denormalized"
        float avg_rating "Denormalized"
        int review_count "Denormalized"
        datetime created_at
        datetime updated_at
        datetime deleted_at
    }

    PRODUCT_VARIANT {
        string id PK "UUID"
        string product_id FK
        string name "Red - XL"
        string sku UK
        int stock
        decimal price_adjustment
        string color
        string size
        boolean is_active
        datetime created_at
        datetime updated_at
    }

    PRODUCT_IMAGE {
        string id PK "UUID"
        string product_id FK
        string image_url
        string alt_text
        int sequence
        boolean is_primary
        datetime created_at
    }

    PRODUCT_REVIEW {
        string id PK "UUID"
        string product_id FK
        string user_id FK
        string order_item_id FK
        int rating "1-5"
        text comment
        boolean is_verified
        datetime created_at
        datetime updated_at
    }

    INVENTORY_LOG {
        string id PK "UUID"
        string product_variant_id FK
        string user_id FK "Who changed"
        int quantity_before
        int quantity_after
        int quantity_change
        string type "RESTOCK, ORDER, ADJUSTMENT, RETURN"
        string reference_id
        text description
        datetime created_at
    }

    ACTIVITY_LOG {
        string id PK "UUID"
        string user_id FK "Nullable for guest"
        string entity_type "USER, PRODUCT, ORDER"
        string entity_id "UUID of affected entity"
        string action "LOGIN, LOGOUT, LOGIN_FAILED, CREATE, UPDATE, DELETE"
        text old_values "JSON - before change"
        text new_values "JSON - after change"
        string ip_address
        string user_agent
        string device_name
        string location "City, Country"
        text description "Human readable"
        datetime created_at
    }

    WISHLIST {
        string id PK "UUID"
        string user_id FK
        string product_id FK
        datetime created_at
    }

    CART {
        string id PK "UUID"
        string user_id FK
        string product_variant_id FK
        int quantity
        datetime created_at
        datetime updated_at
    }

    PROMOTION {
        string id PK "UUID"
        string name
        string code UK
        string type "PERCENTAGE, FIXED_AMOUNT"
        string scope "ALL_PRODUCTS, SPECIFIC_PRODUCTS"
        decimal discount_value
        decimal min_purchase
        decimal max_discount
        int usage_limit
        int usage_per_user
        int usage_count
        boolean is_active
        datetime start_date
        datetime end_date
        datetime created_at
        datetime updated_at
    }

    PROMOTION_PRODUCT {
        string id PK "UUID"
        string promotion_id FK
        string product_id FK
        datetime created_at
    }

    BANNER {
        string id PK "UUID"
        string title
        string subtitle
        string image_url
        string path "Redirect URL"
        int sequence
        boolean is_active
        datetime start_date
        datetime end_date
        datetime created_at
        datetime updated_at
    }

    ORDER {
        string id PK "UUID"
        string order_number UK "ORD-20250114-001"
        string user_id FK
        string address_id FK
        string promotion_id FK
        string promotion_code_snapshot
        decimal subtotal
        decimal discount_amount
        decimal shipping_cost
        decimal final_amount
        string status "PENDING, PAID, PROCESSING, SHIPPED, DELIVERED, CANCELLED"
        string payment_method "BANK_TRANSFER, EWALLET, COD"
        string payment_status "UNPAID, PAID, FAILED, REFUNDED"
        string payment_url
        string tracking_number
        string shipping_carrier
        text notes
        text cancel_reason
        datetime paid_at
        datetime shipped_at
        datetime delivered_at
        datetime created_at
        datetime updated_at
    }

    ORDER_ITEM {
        string id PK "UUID"
        string order_id FK
        string product_variant_id FK
        string product_name_snapshot
        string variant_name_snapshot
        string sku_snapshot
        string image_url_snapshot
        int quantity
        decimal unit_price
        decimal subtotal
        decimal discount_amount
        datetime created_at
    }
```
