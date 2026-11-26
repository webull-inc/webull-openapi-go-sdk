package webull

// Category identifies the instrument category used across API requests.

type Category string

const (
	CategoryCNStock   Category = "CN_STOCK"
	CategoryHKStock   Category = "HK_STOCK"
	CategoryHKETF     Category = "HK_ETF"
	CategoryUSStock   Category = "US_STOCK"
	CategoryUSETF     Category = "US_ETF"
	CategoryUSOption  Category = "US_OPTION"
	CategoryUSFutures Category = "US_FUTURES"
	CategoryUSCrypto  Category = "US_CRYPTO"
	CategoryUSEvent   Category = "US_EVENT"
	CategoryHKFutures Category = "HK_FUTURES"
)
