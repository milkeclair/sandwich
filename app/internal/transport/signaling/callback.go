package signaling

import (
	"context"
	"crypto/rand"
	"net"
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

const callbackTimeout = 5 * time.Second

type prompt struct {
	origin string
	open   func(string) error
}
type callback struct {
	host  string
	nonce string
	code  chan string
}

func (c callback) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Cache-Control", "no-store")
	writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	writer.Header().Set("Referrer-Policy", "no-referrer")

	params := request.URL.Query()
	if request.Method != http.MethodGet || request.Host != c.host || request.URL.Path != "/callback" || len(params["state"]) != 1 || params.Get("state") != c.nonce {
		writer.WriteHeader(http.StatusBadRequest)

		return
	}

	code := ""
	if len(params["code"]) == 1 && !params.Has("error") {
		code = params.Get("code")
	}

	select {
	case c.code <- code:
		_, _ = writer.Write([]byte("Sandwich に戻ってください。"))
	default:
		writer.WriteHeader(http.StatusGone)
	}
}

func (info metadata) browser(ctx context.Context, request prompt) (loginResult, error) {
	var config net.ListenConfig

	listener, err := config.Listen(ctx, "tcp4", "127.0.0.1:0")
	if err != nil {
		return loginResult{}, ErrAccess
	}

	defer func() { _ = listener.Close() }()

	reply := callback{host: listener.Addr().String(), nonce: rand.Text(), code: make(chan string, 1)}

	auth, err := info.register(ctx, "http://"+reply.host+"/callback")
	if err != nil {
		return loginResult{}, err
	}

	return reply.receive(ctx, browserLogin{listener: listener, auth: auth, request: request})
}

type browserLogin struct {
	listener net.Listener
	auth     oauth2.Config
	request  prompt
}

func (reply callback) receive(ctx context.Context, login browserLogin) (loginResult, error) {
	auth, request := login.auth, login.request
	server, stopped := reply.serve(login.listener)
	defer func() { _ = server.Close() }()

	verifier := oauth2.GenerateVerifier()
	resource := oauth2.SetAuthURLParam(resourceName, strings.TrimSuffix(request.origin, "/"))

	address := auth.AuthCodeURL(reply.nonce, oauth2.S256ChallengeOption(verifier), resource)
	if ctx.Err() != nil || request.open(address) != nil {
		return loginResult{}, ErrAccess
	}

	code := reply.wait(ctx, stopped)
	if code == "" {
		return loginResult{}, ErrAccess
	}

	token, err := auth.Exchange(context.WithValue(ctx, oauth2.HTTPClient, client), code, oauth2.VerifierOption(verifier), resource)
	if err != nil {
		return loginResult{}, ErrAccess
	}

	return issue(grant{Origin: request.origin, Client: auth.ClientID, Endpoint: auth.Endpoint.TokenURL, Token: token})
}

func (reply callback) wait(ctx context.Context, stopped <-chan struct{}) string {
	select {
	case <-ctx.Done():
		return ""
	case <-stopped:
		return ""
	case code := <-reply.code:
		return code
	}
}

func (reply callback) serve(listener net.Listener) (*http.Server, <-chan struct{}) {
	server := http.Server{Handler: reply, ReadHeaderTimeout: callbackTimeout, WriteTimeout: callbackTimeout, MaxHeaderBytes: transferLimit}

	stopped := make(chan struct{})
	go func() {
		_ = server.Serve(listener)
		close(stopped)
	}()

	return &server, stopped
}
