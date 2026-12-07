package catalog

import (
	"errors"

	"github.com/Ringyuki/shionlib/apps/api/internal/apperror"
)

var ErrSourceUnavailable = apperror.Define(620101, "CATALOG_SOURCE_UNAVAILABLE", apperror.KindUpstreamFailed)

var ErrUnknownSource = apperror.Define(620102, "CATALOG_UNKNOWN_SOURCE", apperror.KindInvalidArgument)

var ErrEntryNotFound = apperror.Define(620103, "CATALOG_ENTRY_NOT_FOUND", apperror.KindNotFound)

var ErrNoChangeFeed = apperror.Define(620104, "CATALOG_NO_CHANGE_FEED", apperror.KindInvalidArgument)

var ErrNotFound = errors.New("catalog entry not found at source")

var ErrRateLimited = errors.New("catalog source rate limited")

var ErrCursorExpired = errors.New("catalog change cursor expired at source")

var ErrExcluded = errors.New("catalog entry excluded locally")
