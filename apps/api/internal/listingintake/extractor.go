package listingintake

import "context"

type Extractor interface {
	Extract(context.Context, ExtractionRequest) (ExtractionResult, error)
}
