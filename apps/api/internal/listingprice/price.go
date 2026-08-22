// Package listingprice owns the supported seller-entered listing price range.
package listingprice

const (
	MinimumPKR   int64 = 100
	MaximumPKR   int64 = 10_000_000
	RangeMessage       = "Price must be between PKR 100 and PKR 10,000,000."
)

func ValidPKR(price int64) bool {
	return price >= MinimumPKR && price <= MaximumPKR
}
