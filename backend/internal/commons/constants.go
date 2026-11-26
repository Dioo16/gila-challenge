package commons

const (
	HeaderAuthorization   = "Authorization"
	HeaderContentType     = "Content-Type"
	HeaderIdempotencyKey  = "Idempotency-Key"
	HeaderRequestID       = "X-Request-ID"
	HeaderAllowOrigin     = "Access-Control-Allow-Origin"
	HeaderAllowHeaders    = "Access-Control-Allow-Headers"
	HeaderAllowMethods    = "Access-Control-Allow-Methods"
	BearerPrefix          = "Bearer "
	ContentTypeJSON       = "application/json"
	CORSAllowHeadersValue = "Content-Type, Authorization, X-Request-ID, Idempotency-Key"
	CORSAllowMethodsValue = "GET, POST, PUT, DELETE, OPTIONS"
)

const (
	QueryQ         = "q"
	QueryCategory  = "category"
	QueryPage      = "page"
	QueryLimit     = "limit"
	QueryMinPrice  = "min_price"
	QueryMaxPrice  = "max_price"
	QueryMinWeight = "min_weight"
	QueryMaxWeight = "max_weight"
	QueryMinRating = "min_rating"
	QueryInStock   = "in_stock"
	QueryTrue      = "true"
	PathParamID    = "id"
)

const (
	DefaultCategory     = "Uncategorized"
	DefaultProductPage  = 1
	DefaultProductLimit = 20
	PaymentProviderFake = "fake"
	JSONFieldCategories = "categories"
	JSONFieldProvider   = "provider"
	JSONFieldError      = "error"
	JSONFieldCode       = "code"
	JSONFieldMessage    = "message"
)

const (
	RoleCustomer = "customer"
	RoleAdmin    = "admin"
)
