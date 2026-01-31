package fetcher

import (
	"crypto/tls"
	"net"
	"net/http"
	"net/http/cookiejar"
	"time"

	"github.com/startup/fetcher/internal/config"
	fetcherrors "github.com/startup/fetcher/internal/errors"
	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/rs/zerolog/log"
	"golang.org/x/net/publicsuffix"
)

// SessionManager manages HTTP clients with cookie jars, keyed by session ID.
type SessionManager struct {
	cache           *lru.Cache[string, *http.Client]
	sharedTransport *http.Transport
	defaultTimeout  time.Duration
}

// NewSessionManager creates a new SessionManager.
// It initializes the shared Transport and the LRU cache.
func NewSessionManager(cfg *config.Config) (*SessionManager, error) {
	// Shared Transport config (High Performance)
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment, // We might need dynamic proxy override in future
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          1000,
		MaxIdleConnsPerHost:   100,
		IdleConnTimeout:       cfg.IdleConnTimeout,
		TLSHandshakeTimeout:   cfg.TLSHandshakeTimeout,
		ExpectContinueTimeout: 1 * time.Second,
		DisableCompression:    false,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
	}

	// LRU Cache for Sessions
	// eviction callback could be added to cleanup if needed, but GC handles structs.
	cache, err := lru.New[string, *http.Client](cfg.MaxSessions)
	if err != nil {
		return nil, err
	}

	return &SessionManager{
		cache:           cache,
		sharedTransport: transport,
		defaultTimeout:  cfg.DefaultTimeout,
	}, nil
}

// GetClient retrieves or creates an http.Client for the given session ID.
// If sessionID is empty, it returns a client without a persisting cookie jar (or a temporary one).
func (sm *SessionManager) GetClient(sessionID string) *http.Client {
	// If no session ID, return a fresh client (stateless)
	if sessionID == "" {
		return sm.createClient(nil)
	}

	// Check cache
	if client, ok := sm.cache.Get(sessionID); ok {
		return client
	}

	// Create new client with jar
	// PublicSuffixList is required for security (prevent supercookies)
	jar, err := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	if err != nil {
		log.Error().Err(err).Msg("Failed to create cookie jar")
		// Fallback to no jar? Or return error?
		// For robustness, returning a client without jar is safer than crashing, 
		// but for a session-aware fetcher, it's a degradation.
		// We'll proceed without jar but log it.
		return sm.createClient(nil)
	}

	client := sm.createClient(jar)
	sm.cache.Add(sessionID, client)
	return client
}

func (sm *SessionManager) createClient(jar http.CookieJar) *http.Client {
	return &http.Client{
		Transport: sm.sharedTransport,
		Jar:       jar,
		Timeout:   sm.defaultTimeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fetcherrors.New(fetcherrors.ErrRedirectLimitExceeded, "stopped after 5 redirects", nil)
			}
			// Validate Scheme on Redirect
			if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
				return fetcherrors.New(fetcherrors.ErrUnsupportedScheme, "redirected to non-http scheme", nil)
			}
			return nil
		},
	}
}

// Close is a placeholder if we need to cleanup transport
func (sm *SessionManager) Close() {
	sm.sharedTransport.CloseIdleConnections()
}
