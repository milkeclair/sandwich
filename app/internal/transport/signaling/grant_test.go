package signaling

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

const endpoint = "https://desk.example.org/"

type oauthTransport func(*http.Request) *http.Response

func (f oauthTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request), nil
}

func useTransport(t *testing.T, send oauthTransport) {
	t.Helper()
	previous := client
	t.Cleanup(func() { client = previous })
	client = &http.Client{Transport: send, CheckRedirect: previous.CheckRedirect}
}

func answerJSON(code int, body string) *http.Response {
	return &http.Response{StatusCode: code, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}
}

func expired(t *testing.T) *memory {
	t.Helper()

	encoded, err := json.Marshal(grant{Origin: endpoint, Client: "test", Endpoint: endpoint + "token", Token: &oauth2.Token{AccessToken: "old", RefreshToken: "refresh", Expiry: time.Unix(1, 0)}})
	if err != nil {
		t.Fatal(err)
	}

	return &memory{string(encoded)}
}

func TestGrantRenew(t *testing.T) {
	store := expired(t)
	useTransport(t, func(request *http.Request) *http.Response {
		if request.URL.String() != endpoint+"token" || request.PostFormValue("refresh_token") != "refresh" || request.PostFormValue("client_id") != "test" {
			t.Error("更新要求が不正です")
		}

		return answerJSON(http.StatusOK, `{"access_token":"new","refresh_token":"rotated","token_type":"Bearer","expires_in":900}`)
	})

	key, err := Stored(endpoint, store)
	if err != nil || key != "new" || !strings.Contains(store.value, "rotated") {
		t.Fatal("更新結果を保存できません")
	}
}

func TestGrantRevoked(t *testing.T) {
	store := expired(t)
	previous := store.value
	useTransport(t, func(*http.Request) *http.Response {
		return answerJSON(http.StatusBadRequest, `{"error":"invalid_grant"}`)
	})

	if key, err := Stored(endpoint, store); key != "" || err != nil || store.value != previous {
		t.Fatal("失効時は保存分を消さず本人確認を要求します")
	}
}

func TestGrantRedirect(t *testing.T) {
	store := expired(t)
	previous := store.value
	useTransport(t, func(request *http.Request) *http.Response {
		if request.URL.String() != endpoint+"token" {
			t.Error("転送先に認証を送信しました")
		}

		response := answerJSON(http.StatusTemporaryRedirect, "")
		response.Header.Set("Location", "https://elsewhere.example.org/")

		return response
	})

	if key, err := Stored(endpoint, store); key != "" || err == nil || store.value != previous {
		t.Fatal("更新の失敗で認証情報を変更しました")
	}
}

func TestGrantOrigin(t *testing.T) {
	useTransport(t, func(*http.Request) *http.Response {
		t.Error("別の仲介先に接続しました")

		return answerJSON(http.StatusForbidden, "")
	})

	if key, err := Stored("https://other.example.org/", expired(t)); key != "" || err != nil {
		t.Fatal("別の仲介先で認証を再利用しました")
	}
}

func TestCallbackState(t *testing.T) {
	cb := callback{host: "127.0.0.1:56000", nonce: "correct", code: make(chan string, 1)}
	w := httptest.NewRecorder()
	cb.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+cb.host+"/callback?code=code&state=wrong", nil))

	if w.Code != http.StatusBadRequest || len(cb.code) != 0 {
		t.Fatal("別の認可処理の応答を受理しました")
	}
}

func TestBrowserGrant(t *testing.T) {
	var challenge string
	grantTransport(t, &challenge)

	result, err := authorize(t.Context(), endpoint, func(address string) error {
		target, err := url.Parse(address)
		if err != nil {
			return err
		}

		params := target.Query()

		challenge = params.Get("code_challenge")
		if params.Get("code_challenge_method") != "S256" || params.Get("state") == "" || params.Get("resource") != "https://desk.example.org" {
			return ErrAccess
		}

		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, params.Get("redirect_uri")+"?code=example&state="+url.QueryEscape(params.Get("state")), nil)
		if err != nil {
			return err
		}

		reply, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}

		return reply.Body.Close()
	})
	if err != nil || result.token != "session" || !strings.Contains(result.record, "refresh") {
		t.Fatal("保存用と送信用の認証を分離できません", err)
	}
}

func grantTransport(t *testing.T, challenge *string) {
	t.Helper()
	useTransport(t, func(request *http.Request) *http.Response {
		switch request.URL.Path {
		case "/.well-known/oauth-authorization-server":
			return answerJSON(http.StatusOK, `{"issuer":"https://desk.example.org","registration_endpoint":"https://desk.example.org/register","authorization_endpoint":"https://desk.example.org/auth","token_endpoint":"https://desk.example.org/token"}`)
		case "/register":
			return answerJSON(http.StatusCreated, `{"client_id":"test","token_endpoint_auth_method":"none"}`)
		case "/token":
			if request.PostFormValue("resource") != "https://desk.example.org" || request.PostFormValue("code") != "example" || oauth2.S256ChallengeFromVerifier(request.PostFormValue("code_verifier")) != *challenge {
				t.Error("認可コードとPKCEを照合できません")
			}

			return answerJSON(http.StatusOK, `{"access_token":"session","refresh_token":"refresh","expires_in":900,"token_type":"Bearer"}`)
		default:
			t.Error("認証先が不正です")

			return answerJSON(http.StatusNotFound, "")
		}
	})
}
