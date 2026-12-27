package signaling

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

const refreshTimeout = 10 * time.Second

type grant struct {
	Origin   string
	Client   string
	Endpoint string
	Token    *oauth2.Token
}

func issue(saved grant) (loginResult, error) {
	if saved.Token == nil || !saved.Token.Valid() || saved.Token.Expiry.IsZero() || !strings.EqualFold(saved.Token.Type(), "Bearer") || strings.ContainsAny(saved.Token.AccessToken, " \r\n\t") {
		return loginResult{}, ErrAccess
	}

	encoded, err := json.Marshal(saved)
	if err != nil || len(encoded) >= transferLimit {
		return loginResult{}, ErrAccess
	}

	return loginResult{record: string(encoded), token: saved.Token.AccessToken}, nil
}

// Stored は暗号化された保存領域から送信用のアクセストークンだけを取り出す。
func Stored(origin string, store Vault) (string, error) {
	raw, err := store.Read()
	if err != nil || raw == "" {
		return "", err
	}

	var saved grant

	valid := json.Unmarshal([]byte(raw), &saved) == nil
	if !valid || saved.Origin != origin || saved.Token == nil || saved.Client == "" || !allowed(origin, saved.Endpoint) || saved.Token.Expiry.IsZero() {
		return "", nil
	}

	if saved.Token.Valid() {
		result, err := issue(saved)

		return result.token, err
	}

	if saved.Token.RefreshToken == "" {
		return "", nil
	}

	return saved.renew(store)
}

func (saved grant) renew(store Vault) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), refreshTimeout)
	defer cancel()

	config := oauth2.Config{ClientID: saved.Client, Endpoint: oauth2.Endpoint{TokenURL: saved.Endpoint, AuthStyle: oauth2.AuthStyleInParams}}

	token, err := config.TokenSource(context.WithValue(ctx, oauth2.HTTPClient, client), saved.Token).Token()
	if err != nil {
		var failure *oauth2.RetrieveError
		if errors.As(err, &failure) && failure.ErrorCode == "invalid_grant" {
			return "", nil
		}

		return "", ErrAccess
	}

	saved.Token = token

	result, err := issue(saved)
	if err != nil {
		return "", err
	}

	if err := store.Write(result.record); err != nil {
		return "", err
	}

	return result.token, nil
}
