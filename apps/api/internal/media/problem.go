package media

import "errors"

// ErrNotFound reports that no readable media asset matches the request. The
// media domain owns this sentinel so HTTP mapping never depends on a database
// driver error escaping the package.
var ErrNotFound = errors.New("media asset not found")
