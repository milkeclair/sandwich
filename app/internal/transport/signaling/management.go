package signaling

import (
	"context"
	"crypto/rand"
	"errors"
	"net"
	"regexp"
	"strings"

	"golang.org/x/oauth2"
)

const (
	managementHost     = "127.0.0.1:51519"
	ManagementCallback = "http://" + managementHost + "/callback"
	managementURL      = "https://dash.cloudflare.com/oauth2/"
)

var clientPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{8,128}$`)

func ValidClient(identifier string) bool {
	return clientPattern.MatchString(identifier)
}

// ManagementToken は配備のたびに利用者のブラウザで認可する。端末ログインの保存領域は使わない。
func ManagementToken(ctx context.Context, identifier string, open func(string) error) (string, error) {
	if !ValidClient(identifier) || open == nil {
		return "", ErrAccess
	}

	wait, cancel := context.WithTimeout(ctx, loginTimeout)
	defer cancel()
	var config net.ListenConfig

	listener, err := config.Listen(wait, "tcp4", managementHost)
	if err != nil {
		return "", errors.New("認可用のポート51519を使用できません。他のセットアップを終了してください")
	}

	defer func() { _ = listener.Close() }()

	receiver := callback{host: managementHost, nonce: rand.Text(), code: make(chan string, 1)}
	server, stopped := receiver.serve(listener)
	defer func() { _ = server.Close() }()

	return receiver.management(wait, managementLogin{auth: managementConfig(identifier), stopped: stopped, open: open})
}

type managementLogin struct {
	auth    oauth2.Config
	open    func(string) error
	stopped <-chan struct{}
}

func (receiver callback) management(wait context.Context, login managementLogin) (string, error) {
	auth := login.auth

	verifier := oauth2.GenerateVerifier()
	if login.open(auth.AuthCodeURL(receiver.nonce, oauth2.S256ChallengeOption(verifier))) != nil {
		return "", ErrAccess
	}

	code := receiver.wait(wait, login.stopped)
	if code == "" {
		return "", ErrAccess
	}

	token, err := auth.Exchange(context.WithValue(wait, oauth2.HTTPClient, client), code, oauth2.VerifierOption(verifier))
	if err != nil || !token.Valid() || !strings.EqualFold(token.Type(), "Bearer") {
		return "", ErrAccess
	}

	return token.AccessToken, nil
}

func managementConfig(identifier string) oauth2.Config {
	return oauth2.Config{
		ClientID: identifier, RedirectURL: ManagementCallback,
		Scopes:   []string{"workers-scripts.edit", "zone-access.write", "zone.read", "dns.read"},
		Endpoint: oauth2.Endpoint{AuthURL: managementURL + "auth", TokenURL: managementURL + "token", AuthStyle: oauth2.AuthStyleInParams},
	}
}
