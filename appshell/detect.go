package appshell

import (
	"net/http"
	"strings"

	"github.com/larsartmann/templ-components/utils/wire"
)

// PartialDetector reports whether a request wants a partial answer, the content region alone, instead of a full document.
type PartialDetector func(*http.Request) bool

// HeaderHistoryRestore is the htmx header that marks a history-restore request (the wire package declares no constant for it). The value is spelled in canonical header form, as the library spells Hx-Request, and header names are case-insensitive on the wire.
const HeaderHistoryRestore = "Hx-History-Restore-Request"

// ByRuntimeHeader reports whether the htmx or Datastar runtime issued the request; it is the default detector.
func ByRuntimeHeader(r *http.Request) bool {
	return wire.IsHTMX(r) || wire.IsDatastar(r)
}

// ByQueryParam reports whether the named query parameter is present with a non-empty value.
func ByQueryParam(name string) PartialDetector {
	return func(r *http.Request) bool {
		return r.URL.Query().Get(name) != ""
	}
}

// ByURLPrefix reports whether the request path has the given prefix.
func ByURLPrefix(prefix string) PartialDetector {
	return func(r *http.Request) bool {
		return strings.HasPrefix(r.URL.Path, prefix)
	}
}

// NotSecFetchNavigate reports whether the request is not a browser navigation: it is true unless the Sec-Fetch-Mode header equals navigate, so a request without that header (curl, a server-side fetch) counts as a partial.
func NotSecFetchNavigate(r *http.Request) bool {
	return r.Header.Get("Sec-Fetch-Mode") != "navigate"
}

// Any reports whether any given detector returns true; it is false when none is given or all are nil, and it skips nil entries defensively.
func Any(detectors ...PartialDetector) PartialDetector {
	return func(r *http.Request) bool {
		for _, detector := range detectors {
			if detector != nil && detector(r) {
				return true
			}
		}

		return false
	}
}

func isHistoryRestore(r *http.Request) bool {
	return r.Header.Get(HeaderHistoryRestore) != ""
}
