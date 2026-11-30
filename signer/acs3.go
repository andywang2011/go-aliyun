package signer

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// AlgorithmACS3 is the ACS3-HMAC-SHA256 algorithm identifier.
const AlgorithmACS3 = "ACS3-HMAC-SHA256"

// SignACS3 applies Aliyun ACS3-HMAC-SHA256 request signing to req.
// body is hashed for x-acs-content-sha256; the AccessKey Secret is never set as a header.
func SignACS3(req *http.Request, body []byte, accessKeyID, accessKeySecret string) error {
	return SignACS3WithClock(req, body, accessKeyID, accessKeySecret, time.Now)
}

// SignACS3WithClock is like SignACS3 but uses now for x-acs-date (tests).
func SignACS3WithClock(req *http.Request, body []byte, accessKeyID, accessKeySecret string, now func() time.Time) error {
	if req == nil {
		return fmt.Errorf("signer: nil request")
	}
	if accessKeyID == "" || accessKeySecret == "" {
		return fmt.Errorf("signer: empty credentials")
	}
	if now == nil {
		now = time.Now
	}

	payloadHash := sha256.Sum256(body)
	payloadHex := hex.EncodeToString(payloadHash[:])

	nonce, err := randomNonce(16)
	if err != nil {
		return err
	}
	date := now().UTC().Format("2006-01-02T15:04:05Z")

	host := req.URL.Host
	if host == "" && req.Host != "" {
		host = req.Host
	}

	req.Header.Set("Host", host)
	req.Header.Set("x-acs-date", date)
	req.Header.Set("x-acs-signature-nonce", nonce)
	req.Header.Set("x-acs-content-sha256", payloadHex)
	req.Header.Set("x-acs-accesskey-id", accessKeyID)
	// Never set x-acs-accesskey-secret.

	signedHeaderNames := []string{
		"host",
		"x-acs-accesskey-id",
		"x-acs-content-sha256",
		"x-acs-date",
		"x-acs-signature-nonce",
	}
	sort.Strings(signedHeaderNames)

	var canonHeaders strings.Builder
	for _, name := range signedHeaderNames {
		canonHeaders.WriteString(name)
		canonHeaders.WriteByte(':')
		canonHeaders.WriteString(strings.TrimSpace(headerValue(req.Header, name)))
		canonHeaders.WriteByte('\n')
	}
	signedHeaders := strings.Join(signedHeaderNames, ";")

	canonicalRequest := strings.Join([]string{
		req.Method,
		canonicalURI(req.URL),
		canonicalQuery(req.URL),
		canonHeaders.String(),
		signedHeaders,
		payloadHex,
	}, "\n")

	hashedRequest := sha256.Sum256([]byte(canonicalRequest))
	stringToSign := AlgorithmACS3 + "\n" + hex.EncodeToString(hashedRequest[:])

	mac := hmac.New(sha256.New, []byte(accessKeySecret))
	_, _ = mac.Write([]byte(stringToSign))
	signature := hex.EncodeToString(mac.Sum(nil))

	req.Header.Set("Authorization", fmt.Sprintf(
		"%s Credential=%s,SignedHeaders=%s,Signature=%s",
		AlgorithmACS3, accessKeyID, signedHeaders, signature,
	))
	return nil
}

func headerValue(h http.Header, canonicalName string) string {
	for k, vals := range h {
		if strings.EqualFold(k, canonicalName) && len(vals) > 0 {
			return vals[0]
		}
	}
	return ""
}

func canonicalURI(u *url.URL) string {
	if u == nil || u.EscapedPath() == "" {
		return "/"
	}
	return u.EscapedPath()
}

func canonicalQuery(u *url.URL) string {
	if u == nil || u.RawQuery == "" {
		return ""
	}
	values, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return u.RawQuery
	}
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		for j, v := range values[k] {
			if i > 0 || j > 0 {
				b.WriteByte('&')
			}
			b.WriteString(url.QueryEscape(k))
			b.WriteByte('=')
			b.WriteString(url.QueryEscape(v))
		}
	}
	return b.String()
}

func randomNonce(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("signer: nonce: %w", err)
	}
	return hex.EncodeToString(buf), nil
}
