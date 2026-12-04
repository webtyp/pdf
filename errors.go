package pdf

import . "webtyp.com/fmt"

var (
	// ErrInvalidSpec reports a JSON payload that could not be decoded into DocumentSpec.
	ErrInvalidSpec = Err("invalid document spec")
	// ErrUnknownBlockKind reports a BlockSpec whose kind is not supported by RenderJSON.
	ErrUnknownBlockKind = Err("unknown block kind")
	// ErrImageNotFound reports an image path that is not in the document's files (the store given to NewDocument).
	ErrImageNotFound = Err("image not found")
)
