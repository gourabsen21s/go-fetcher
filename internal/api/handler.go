package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"

	"github.com/startup/fetcher/internal/config"
	fetcherrors "github.com/startup/fetcher/internal/errors"
	"github.com/startup/fetcher/internal/fetcher"
	"github.com/startup/fetcher/internal/metrics"
	"github.com/rs/zerolog/log"
)

type FetchHandler struct {
	Service          *fetcher.Service
	Config           *config.Config
	ConcurrencyLimit chan struct{}
}

// EscapingWriter wraps an io.Writer and escapes characters for JSON string compatibility.
type EscapingWriter struct {
	w io.Writer
}

var hex = "0123456789abcdef"

func (e *EscapingWriter) Write(p []byte) (n int, err error) {
	// Optimization: Scan for chars needing escape
	start := 0
	for i := 0; i < len(p); i++ {
		c := p[i]
		if c >= 0x20 && c != '"' && c != '\\' && c != '<' && c != '>' && c != '&' {
			continue
		}
		
		if i > start {
			if _, err := e.w.Write(p[start:i]); err != nil {
				return i, err
			}
		}

		start = i + 1
		switch c {
		case '"', '\\':
			if _, err := e.w.Write([]byte{'\\', c}); err != nil {
				return i, err
			}
		case '\b':
			if _, err := e.w.Write([]byte(`\b`)); err != nil {
				return i, err
			}
		case '\f':
			if _, err := e.w.Write([]byte(`\f`)); err != nil {
				return i, err
			}
		case '\n':
			if _, err := e.w.Write([]byte(`\n`)); err != nil {
				return i, err
			}
		case '\r':
			if _, err := e.w.Write([]byte(`\r`)); err != nil {
				return i, err
			}
		case '\t':
			if _, err := e.w.Write([]byte(`\t`)); err != nil {
				return i, err
			}
		default:
			if c < 0x20 {
				if _, err := e.w.Write([]byte(`\u00` + string(hex[c>>4]) + string(hex[c&0xF]))); err != nil {
					return i, err
				}
			} else {
				if _, err := e.w.Write([]byte{c}); err != nil {
					return i, err
				}
			}
		}
	}
	
	if start < len(p) {
		if _, err := e.w.Write(p[start:]); err != nil {
			return len(p), err
		}
	}
	return len(p), nil
}

func (h *FetchHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	metrics.IncTotal()
	
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, fetcherrors.ErrMethodNotAllowed)
		return
	}

	// Concurrency Check (Fail fast)
	select {
	case h.ConcurrencyLimit <- struct{}{}:
		metrics.IncActive()
		defer func() {
			metrics.DecActive()
			<-h.ConcurrencyLimit
		}()
	default:
		metrics.IncErrors()
		h.writeError(w, http.StatusTooManyRequests, fetcherrors.ErrTooManyRequests)
		return
	}

	var req fetcher.FetchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		metrics.IncErrors()
		h.writeError(w, http.StatusBadRequest, fetcherrors.ErrBadRequest)
		return
	}

	if req.TimeoutMs == 0 {
		req.TimeoutMs = int(h.Config.DefaultTimeout.Milliseconds())
	}
	if req.MaxBytes == 0 {
		req.MaxBytes = h.Config.MaxResponseBytes
	}
	if req.URL == "" {
		h.writeError(w, http.StatusBadRequest, fetcherrors.ErrInvalidURL)
		return
	}

	// Execute with Context Safety
	resp, err := h.Service.Execute(r.Context(), req)
	if err != nil {
		h.handleFetchError(w, err)
		return
	}
	defer resp.Body.Close()

	// Headers & Hygiene
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Filter Headers
	cleanHeaders := make(map[string]string)
	for k, v := range resp.Header {
		// Hygiene: Filter hop-by-hop
		kLower := strings.ToLower(k)
		if isHopByHop(kLower) {
			continue
		}
		cleanHeaders[k] = strings.Join(v, ", ")
	}

	prefixData := struct {
		Status  int               `json:"status"`
		Headers map[string]string `json:"headers"`
	}{
		Status:  resp.StatusCode,
		Headers: cleanHeaders,
	}

	prefixJson, _ := json.Marshal(prefixData)
	w.Write(prefixJson[:len(prefixJson)-1])
	w.Write([]byte(`,"body":"`))

	limitReader := &fetcher.BodyLimitReader{
		R: resp.Body,
		N: req.MaxBytes,
	}
	escaper := &EscapingWriter{w: w}
	
	n, err := io.Copy(escaper, limitReader)
	metrics.AddBytes(n)
	
	if err != nil {
		log.Warn().Err(err).Str("url", req.URL).Msg("Stream interrupted")
		// Cannot change status code now. Just stop.
		return
	}

	w.Write([]byte(`"}`))
}

func (h *FetchHandler) writeError(w http.ResponseWriter, code int, errType fetcherrors.ErrorType) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": string(errType)})
}

func (h *FetchHandler) handleFetchError(w http.ResponseWriter, err error) {
	metrics.IncErrors()
	
	var appErr *fetcherrors.AppError
	if errors.As(err, &appErr) {
		// Map AppError types to HTTP codes
		code := http.StatusBadGateway
		switch appErr.Type {
		case fetcherrors.ErrInvalidURL, fetcherrors.ErrUnsupportedScheme:
			code = http.StatusBadRequest
		case fetcherrors.ErrTimeout:
			code = http.StatusGatewayTimeout
		case fetcherrors.ErrMaxBytesExceeded:
			code = http.StatusBadGateway // Or 413?
		case fetcherrors.ErrRedirectLimitExceeded:
			code = http.StatusBadGateway
		}
		h.writeError(w, code, appErr.Type)
		return
	}

	// Fallback for standard errors
	if errors.Is(err, context.DeadlineExceeded) {
		h.writeError(w, http.StatusGatewayTimeout, fetcherrors.ErrTimeout)
		return
	}
	if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
		h.writeError(w, http.StatusGatewayTimeout, fetcherrors.ErrTimeout)
		return
	}

	// Catch-all
	h.writeError(w, http.StatusBadGateway, fetcherrors.ErrConnectionFailed)
}

func isHopByHop(header string) bool {
	switch header {
	case "connection", "keep-alive", "proxy-authenticate", "proxy-authorization",
		"te", "trailers", "transfer-encoding", "upgrade":
		return true
	}
	return false
}
