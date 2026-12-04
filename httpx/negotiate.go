package httpx

import (
	"net/http"
	"strconv"
	"strings"

	errorfamily "github.com/larsartmann/go-error-family"
)

// Negotiate picks the best media type from offers for the request's
// Accept header (RFC 9110 §12.5.1) — the one-line answer for handlers
// that serve the same resource in several representations:
//
//	switch httpx.Negotiate(r, "text/html", "application/json") {
//	case "text/html":
//		renderPage(w, r)
//	default:
//		renderJSON(w, r)
//	}
//
// Ranking: q-value first, then match specificity (exact type beats
// subtype wildcard beats */*), then the offers' own order — the first
// offer is the server's preference and wins every tie. An absent Accept
// header accepts anything (first offer). A q of 0 is an explicit
// refusal: that offer can never win. When the header mentions none of
// the offers and carries no wildcard, no representation is acceptable —
// Negotiate returns "" and the caller answers 406 (or serves its
// default; both are defensible, the battery only makes the situation
// visible).
//
// Media types compare on their bare, lowercased form; parameters
// (charset, q, vendor specifics) affect only the quality value.
func Negotiate(r *http.Request, offers ...string) string {
	if len(offers) == 0 {
		return ""
	}

	accept := r.Header.Get("Accept")

	best := negotiationCandidate{index: -1, quality: 0, specificity: 0}

	for i, offer := range offers {
		candidate := negotiationCandidate{
			index:       i,
			quality:     0,
			specificity: -1,
		}

		if quality, specificity, mentioned := negotiateMatch(bareMediaType(offer), accept); mentioned {
			if quality == 0 {
				continue // explicit refusal can never win
			}

			candidate.quality = quality
			candidate.specificity = specificity
		} else if accept != "" {
			// The header names types but none of them (nor any wildcard)
			// accepts this offer — it is not acceptable, not a default.
			continue
		}

		if best.index == -1 || candidate.beats(best) {
			best = candidate
		}
	}

	if best.index == -1 {
		return ""
	}

	return offers[best.index]
}

// negotiationCandidate is one offer's standing in the Negotiate ranking.
// A candidate the header never mentioned stays eligible at the bottom
// (specificity -1): it loses to any explicit mention but keeps the
// offers' preference order among its own kind.
type negotiationCandidate struct {
	quality     float64
	specificity int
	index       int
}

func (c negotiationCandidate) beats(other negotiationCandidate) bool {
	if c.quality != other.quality {
		return c.quality > other.quality
	}

	if c.specificity != other.specificity {
		return c.specificity > other.specificity
	}

	return c.index < other.index
}

// negotiateMatch finds how the Accept header values a given bare media
// type: the best (q, specificity) among all entries that accept it. An
// absent header accepts everything at wildcard level (RFC: absent Accept
// = */*). specificity: 2 = exact type, 1 = subtype wildcard (type/*),
// 0 = */*.
func negotiateMatch(bareOffer, accept string) (float64, int, bool) {
	if accept == "" {
		return 1, 0, true // absent header: everything acceptable at wildcard preference
	}

	best := negotiationCandidate{index: -1, quality: 0, specificity: 0}

	for entry := range strings.SplitSeq(accept, ",") {
		mediaRange, params, _ := strings.Cut(entry, ";")

		specificity, ok := rangeMatches(bareOffer, bareMediaType(mediaRange))
		if !ok {
			continue
		}

		quality := qualityParam(params)

		// The MOST SPECIFIC matching range governs (RFC: a specific
		// reference takes precedence over a less specific one) — a q=0 on
		// the exact type is a refusal a wildcard cannot resurrect.
		if best.index == -1 || specificity > best.specificity ||
			(specificity == best.specificity && quality > best.quality) {
			best = negotiationCandidate{quality: quality, specificity: specificity, index: 0}
		}
	}

	if best.index == -1 {
		return 0, 0, false
	}

	return best.quality, best.specificity, true
}

// rangeMatches reports whether an Accept media range accepts the offer's
// bare type, and how specifically.
func rangeMatches(bareOffer, bareRange string) (int, bool) {
	switch {
	case bareRange == "*/*" || bareRange == "*":
		return 0, true
	case strings.HasSuffix(bareRange, "/*"):
		offerType, _, _ := strings.Cut(bareOffer, "/")
		rangeType, _, _ := strings.Cut(bareRange, "/")

		return 1, offerType == rangeType
	default:
		return 2, bareOffer == bareRange
	}
}

// bareMediaType extracts the lowercased media type from a header value,
// stripping parameters: "text/html; q=0.5" → "text/html".
func bareMediaType(headerValue string) string {
	mediaType, _, _ := strings.Cut(headerValue, ";")

	return strings.ToLower(strings.TrimSpace(mediaType))
}

// qualityParam extracts the q parameter (case-insensitive name, RFC 9110
// §5.6.2.1) from a parameter list, defaulting to 1 and clamped to
// [0,1]; malformed values fall back to the default so a parseable q
// elsewhere in the entry still wins.
func qualityParam(params string) float64 {
	for param := range strings.SplitSeq(params, ";") {
		name, value, _ := strings.Cut(param, "=")
		if !strings.EqualFold(strings.TrimSpace(name), "q") {
			continue
		}

		q, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil || q < 0 || q > 1 {
			continue
		}

		return q
	}

	return 1
}

// ErrUnsupportedMediaType is returned by [RequestCodec] when the request
// declares a Content-Type the battery cannot decode. It carries the
// Rejection family with HTTP status 415, so [WriteError] renders it with
// the exact status and the no-leak contract.
var ErrUnsupportedMediaType error = &unsupportedMediaTypeError{}

type unsupportedMediaTypeError struct{}

func (*unsupportedMediaTypeError) Error() string {
	return "httpx: the request's Content-Type is not a supported media type (want JSON or CBOR)"
}

func (*unsupportedMediaTypeError) ErrorFamily() errorfamily.Family { return errorfamily.Rejection }

func (*unsupportedMediaTypeError) ErrorCode() string { return "negotiate.unsupported_media_type" }

func (*unsupportedMediaTypeError) HTTPStatus() int { return http.StatusUnsupportedMediaType }
