package signaling

import (
	"context"
	"crypto/rand"
	"errors"
	"net"
	"regexp"
	"slices"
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

type ManagementGrant struct {
	ClientID string
	Create   bool
}

// ManagementToken は配備のたびに利用者のブラウザで認可する。端末ログインの保存領域は使わない。
func ManagementToken(ctx context.Context, grant ManagementGrant, open func(string) error) (string, error) {
	if !ValidClient(grant.ClientID) || open == nil {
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

	return receiver.management(wait, managementLogin{auth: managementConfig(grant), stopped: stopped, open: open})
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

	if raw := token.Extra("scope"); raw != nil {
		scope, ok := raw.(string)
		if !ok || !granted(auth.Scopes, scope) {
			return "", errors.New("Cloudflare の許可が不足しています。新規構築では Workers Admin と Workers Routes Write も許可してください")
		}
	}

	return token.AccessToken, nil
}

func managementConfig(grant ManagementGrant) oauth2.Config {
	scopes := []string{"workers-scripts.edit", "zone-access.write", "zone.read", "dns.read"}
	if grant.Create {
		scopes = append(scopes, "workers-scripts.admin", "workers-routes.write")
	}

	return oauth2.Config{
		ClientID: grant.ClientID, RedirectURL: ManagementCallback,
		Scopes:   scopes,
		Endpoint: oauth2.Endpoint{AuthURL: managementURL + "auth", TokenURL: managementURL + "token", AuthStyle: oauth2.AuthStyleInParams},
	}
}

func granted(required []string, scope string) bool {
	permissions := strings.Fields(scope)
	for _, name := range required {
		if !slices.Contains(permissions, name) {
			return false
		}
	}

	return true
}
