package signaling

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

const (
	accessTimeout = 15 * time.Second
	transferLimit = 65536
	loginTimeout  = 3 * time.Minute
	resourceName  = "resource"
)

var client = &http.Client{Timeout: accessTimeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

type metadata struct {
	Issuer   string `json:"issuer"`
	Login    string `json:"authorization_endpoint"`
	Exchange string `json:"token_endpoint"`
	Register string `json:"registration_endpoint"`
}

type loginResult struct{ token, record string }

func allowed(origin, endpoint string) bool {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != httpsScheme || u.User != nil || u.Hostname() == "" || u.Fragment != "" || u.RawQuery != "" || u.ForceQuery {
		return false
	}

	return "https://"+u.Host+"/" == origin || (u.Port() == "" && strings.HasSuffix(u.Hostname(), ".cloudflareaccess.com"))
}

func discover(ctx context.Context, origin string) (metadata, error) {
	var info metadata
	if origin == "" || Address(origin) != origin {
		return info, ErrAccess
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, origin+".well-known/oauth-authorization-server", nil)
	if err != nil || readJSON(req, &info) != nil {
		return info, ErrAccess
	}

	for _, endpoint := range []string{info.Issuer, info.Login, info.Exchange, info.Register} {
		if !allowed(origin, endpoint) {
			return metadata{}, ErrAccess
		}
	}

	return info, nil
}

func readJSON(req *http.Request, result any) error {
	response, err := client.Do(req)
	if err != nil {
		return ErrAccess
	}

	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusCreated {
		return ErrAccess
	}

	raw, err := io.ReadAll(io.LimitReader(response.Body, transferLimit+1))
	if err != nil || len(raw) > transferLimit || json.Unmarshal(raw, result) != nil {
		return ErrAccess
	}

	return nil
}

func (info metadata) register(ctx context.Context, callback string) (oauth2.Config, error) {
	body, err := json.Marshal(map[string]any{
		"client_name": "Sandwich", "redirect_uris": []string{callback},
		"grant_types":    []string{"authorization_code", "refresh_token"},
		"response_types": []string{"code"}, "token_endpoint_auth_method": "none",
	})
	if err != nil {
		return oauth2.Config{}, ErrAccess
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, info.Register, bytes.NewReader(body))
	if err != nil {
		return oauth2.Config{}, ErrAccess
	}

	req.Header.Set("Content-Type", "application/json")

	var registration struct {
		Client string `json:"client_id"`
		Method string `json:"token_endpoint_auth_method"`
	}
	if readJSON(req, &registration) != nil || registration.Client == "" || (registration.Method != "" && registration.Method != "none") {
		return oauth2.Config{}, ErrAccess
	}

	return oauth2.Config{ClientID: registration.Client, RedirectURL: callback, Endpoint: oauth2.Endpoint{AuthURL: info.Login, TokenURL: info.Exchange, AuthStyle: oauth2.AuthStyleInParams}}, nil
}

func authorize(ctx context.Context, origin string, open func(string) error) (loginResult, error) {
	if open == nil {
		return loginResult{}, ErrAccess
	}

	wait, cancel := context.WithTimeout(ctx, loginTimeout)
	defer cancel()

	info, err := discover(wait, origin)
	if err != nil {
		return loginResult{}, err
	}

	return info.browser(wait, prompt{origin: origin, open: open})
}

func loginRequired(response *http.Response) bool {
	scheme, _, _ := strings.Cut(response.Header.Get("WWW-Authenticate"), " ")

	return response.StatusCode == http.StatusUnauthorized && strings.EqualFold(scheme, "Bearer")
}
