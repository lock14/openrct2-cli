package fsutil

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// ValidateDownloadURL ensures rawURL uses https:// with a non-empty host,
// permitting http:// only for loopback hosts so local tests can use
// httptest.NewServer.
func ValidateDownloadURL(rawURL string) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return fmt.Errorf("invalid download URL %q: %w", rawURL, err)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme == "https" && parsed.Host != "" {
		return nil
	}
	if scheme == "http" && isLoopbackHost(parsed.Hostname()) {
		return nil
	}
	return fmt.Errorf("refusing non-https download URL %q", rawURL)
}

func isLoopbackHost(host string) bool {
	clean := strings.TrimSpace(strings.ToLower(host))
	if clean == "localhost" {
		return true
	}
	ip := net.ParseIP(clean)
	return ip != nil && ip.IsLoopback()
}

// NewSafeHTTPClient returns a shallow copy of client (or a new client with
// defaultTimeout when nil) enforcing a 10-redirect cap and rejecting HTTPS
// downgrade redirects.
func NewSafeHTTPClient(client *http.Client, defaultTimeout time.Duration) *http.Client {
	var safeClient http.Client
	if client == nil {
		transport := http.DefaultTransport.(*http.Transport).Clone()
		transport.ResponseHeaderTimeout = 30 * time.Second
		safeClient = http.Client{
			Timeout:   defaultTimeout,
			Transport: transport,
		}
	} else {
		safeClient = *client
	}
	origRedirect := safeClient.CheckRedirect
	safeClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		if len(via) > 0 && strings.EqualFold(via[len(via)-1].URL.Scheme, "https") &&
			!strings.EqualFold(req.URL.Scheme, "https") {
			return fmt.Errorf("refusing redirect downgrade from https to %s", req.URL.Scheme)
		}
		if origRedirect != nil {
			return origRedirect(req, via)
		}
		return nil
	}
	return &safeClient
}

// DownloadVerifiedContext fetches url under ctx using client, rejects
// non-HTTPS initial URLs (except loopback), HTTPS downgrade redirects, and
// payloads exceeding MaxDownloadBytes, verifies HTTP 200 OK and optional
// expectedSHA256, and writes atomically to targetPath.
func DownloadVerifiedContext(
	ctx context.Context,
	client *http.Client,
	rawURL, targetPath, expectedSHA256 string,
	perm os.FileMode,
) (int64, error) {
	if targetPath == "" {
		return 0, errors.New("empty target path")
	}
	if err := ValidateDownloadURL(rawURL); err != nil {
		return 0, err
	}
	cleanSum, err := ValidateSHA256Hex(expectedSHA256)
	if err != nil {
		return 0, err
	}
	if ctx == nil {
		ctx = context.Background()
	}

	safeClient := NewSafeHTTPClient(client, 10*time.Minute)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", UserAgent)

	resp, err := safeClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return 0, fmt.Errorf("unexpected HTTP status %d", resp.StatusCode)
	}

	hasher := sha256.New()
	lr := &io.LimitedReader{R: resp.Body, N: MaxDownloadBytes + 1}
	written, _, err := writeReaderTempAndRename(
		targetPath,
		io.TeeReader(lr, hasher),
		perm,
		true,
		func() error {
			if lr.N <= 0 {
				return fmt.Errorf("download from %s exceeds maximum size (%d bytes)", rawURL, MaxDownloadBytes)
			}
			if cleanSum != "" {
				actualSum := hex.EncodeToString(hasher.Sum(nil))
				if !strings.EqualFold(actualSum, cleanSum) {
					return fmt.Errorf("sha256 mismatch for %s: got %s, want %s", rawURL, actualSum, cleanSum)
				}
			}
			return nil
		},
	)
	return written, err
}
