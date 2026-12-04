package httpx

import (
	"net/http"
	"strings"

	"github.com/larsartmann/go-codec"
	errorfamily "github.com/larsartmann/go-error-family"
)

// RequestCodec resolves the [codec.Codec] for decoding the REQUEST body
// from its Content-Type — the go-codec seam of the negotiation battery:
// application/json (and +json structured suffixes, RFC 6839) decode as
// JSON, application/cbor (+cbor) as CBOR, and an empty Content-Type
// defaults to JSON. Anything else returns ErrUnsupportedMediaType
// (415 through [WriteError]).
//
//	reqCodec, err := httpx.RequestCodec(r)
//	if err != nil {
//		httpx.WriteError(w, r, err)
//
//		return
//	}
func RequestCodec(r *http.Request) (codec.Codec, error) {
	contentType := r.Header.Get("Content-Type")

	switch enc, ok := encodingForContentType(contentType); {
	case ok:
		return codec.ForEncoding(enc) //nolint:wrapcheck // ForEncoding's classified error is the honest return
	default:
		return nil, errorfamily.Wrapf(
			ErrUnsupportedMediaType, errorfamily.Rejection,
			"negotiate.unsupported_media_type",
			"Content-Type %q is not decodable (want JSON or CBOR)", contentType,
		).WithHTTPStatus(http.StatusUnsupportedMediaType)
	}
}

// ResponseCodec resolves the [codec.Codec] for encoding the RESPONSE body
// from the Accept header, falling back to reqCodec (typically
// RequestCodec's result) when the client expresses no preference:
// absent header, wildcards, or only unrelated types. With both
// encodings mentioned, the higher q wins and a tie prefers CBOR
// (denser); q=0 is an explicit refusal and the refused encoding is never
// served when the other is available. Responses chosen this way should
// carry "Vary: Accept" so caches key on the negotiation dimension.
//
// Only the media type is negotiated — Accept-Charset and
// Accept-Encoding (transport codings) are out of scope.
func ResponseCodec(r *http.Request, reqCodec codec.Codec) codec.Codec {
	accept := r.Header.Get("Accept")

	cborQ, cborWanted := codecQuality(accept, codec.EncodingCBOR)
	jsonQ, jsonWanted := codecQuality(accept, codec.EncodingJSON)

	jsonCodec := codecForEncoding(codec.EncodingJSON)
	cborCodec := codecForEncoding(codec.EncodingCBOR)

	if cborWanted && jsonWanted {
		return pickBetweenCodecs(jsonQ, cborQ, jsonCodec, cborCodec, reqCodec)
	}

	switch {
	case cborWanted:
		if cborQ > 0 {
			return cborCodec
		}

		if reqCodec.Encoding() == codec.EncodingCBOR {
			return jsonCodec
		}

		return reqCodec
	case jsonWanted:
		if jsonQ > 0 {
			return jsonCodec
		}

		if reqCodec.Encoding() == codec.EncodingJSON {
			return cborCodec
		}

		return reqCodec
	default:
		return reqCodec
	}
}

// codecQuality reports the highest q the Accept header assigns to any
// media type representing enc (bare type or structured-suffix variant,
// RFC 6839), and whether such a type is mentioned at all. Wildcards do
// not count as a mention: they express no preference between JSON and
// CBOR, so callers fall back to the request codec when only wildcards
// match (the recorded negotiation contract).
func codecQuality(accept string, enc codec.Encoding) (float64, bool) {
	base, suffix := "application/json", "+json"
	if enc == codec.EncodingCBOR {
		base, suffix = "application/cbor", "+cbor"
	}

	var (
		quality   float64
		mentioned bool
	)

	for entry := range strings.SplitSeq(accept, ",") {
		mediaRange, params, _ := strings.Cut(entry, ";")

		bare := bareMediaType(mediaRange)
		if bare != base && !strings.HasSuffix(bare, suffix) {
			continue
		}

		if q := qualityParam(params); !mentioned || q > quality {
			quality, mentioned = q, true
		}
	}

	return quality, mentioned
}

// pickBetweenCodecs resolves the both-mentioned branch: higher q wins,
// tie prefers CBOR (denser), both refused falls back to the request codec.
func pickBetweenCodecs(jsonQ, cborQ float64, jsonCodec, cborCodec, reqCodec codec.Codec) codec.Codec {
	switch {
	case jsonQ > cborQ:
		return jsonCodec
	case cborQ > jsonQ, cborQ > 0:
		return cborCodec
	default:
		return reqCodec
	}
}

func codecForEncoding(enc codec.Encoding) codec.Codec {
	resolved, err := codec.ForEncoding(enc)
	if err != nil {
		// Unreachable for the two built-in encodings above; ForEncoding
		// only fails for unknown encodings, which these are not.
		panic(err)
	}

	return resolved
}

// encodingForContentType maps a Content-Type value to its codec
// encoding, honoring structured suffixes (RFC 6839): vendored types like
// application/vnd.acme+cbor count as their base type.
func encodingForContentType(contentType string) (codec.Encoding, bool) {
	if contentType == "" {
		return codec.EncodingJSON, true // no declaration: JSON is the battery default
	}

	bare := bareMediaType(contentType)

	switch {
	case bare == "application/cbor" || strings.HasSuffix(bare, "+cbor"):
		return codec.EncodingCBOR, true
	case bare == "application/json" || strings.HasSuffix(bare, "+json"):
		return codec.EncodingJSON, true
	default:
		return "", false
	}
}
