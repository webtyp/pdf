package pdf

import . "webtyp.com/fmt"

var (
	// ErrInvalidSpec reports a JSON payload that could not be decoded into DocumentSpec.
	ErrInvalidSpec = Err("pdf", "invalid document spec")
	// ErrUnknownBlockKind reports a BlockSpec whose kind is not supported by RenderJSON.
	ErrUnknownBlockKind = Err("pdf", "unknown block kind")
)
