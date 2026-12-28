package signaling

import (
	"net/http"
	"net/url"
	"testing"

	"golang.org/x/oauth2"
)

func TestManagementLogin(t *testing.T) {
	const identifier = "example-client"
	var challenge string

	useTransport(t, func(request *http.Request) *http.Response {
		if request.URL.String() != "https://dash.cloudflare.com/oauth2/token" || request.PostFormValue("client_id") != identifier || request.PostFormValue("code") != "test" || request.PostFormValue("client_secret") != "" || request.Header.Get("Authorization") != "" || oauth2.S256ChallengeFromVerifier(request.PostFormValue("code_verifier")) != challenge {
			t.Error("管理用の認可コードを照合できません")
		}

		return answerJSON(http.StatusOK, `{"access_token":"temporary","token_type":"Bearer","expires_in":900}`)
	})

	result, err := ManagementToken(t.Context(), ManagementGrant{ClientID: identifier}, func(address string) error {
		target, err := url.Parse(address)
		if err != nil {
			return err
		}

		params := target.Query()

		challenge = params.Get("code_challenge")
		if target.Host != "dash.cloudflare.com" || target.Path != "/oauth2/auth" || params.Get("redirect_uri") != ManagementCallback || params.Get("code_challenge_method") != "S256" || params.Get("state") == "" {
			return ErrAccess
		}

		return finishManagement(t, params.Get("state"))
	})
	if err != nil || result != "temporary" {
		t.Fatal("管理OAuthの認可が完了しません", err)
	}
}

func finishManagement(t *testing.T, nonce string) error {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, ManagementCallback+"?code=test&state="+url.QueryEscape(nonce), nil)
	if err != nil {
		return err
	}

	reply, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}

	return reply.Body.Close()
}

func TestInvalidClient(t *testing.T) {
	_, err := ManagementToken(t.Context(), ManagementGrant{ClientID: "https://example.org/"}, func(string) error {
		t.Fatal("不正なIDで認可を開始しました")

		return nil
	})
	if err == nil {
		t.Fatal("不正なIDを許可しました")
	}
}

func TestManagementScopes(t *testing.T) {
	const expected = "workers-scripts.edit zone-access.write zone.read dns.read"

	var scopes []string

	_, err := ManagementToken(t.Context(), ManagementGrant{ClientID: "example-client"}, func(address string) error {
		target, parseErr := url.Parse(address)
		if parseErr != nil {
			t.Fatal(parseErr)
		}

		scopes = target.Query()["scope"]

		return ErrAccess
	})
	if err == nil {
		t.Fatal("認可を中止したのに成功しました")
	}

	if len(scopes) != 1 || scopes[0] != expected {
		t.Fatalf("管理用の要求権限が異なります: %q", scopes)
	}
}

func TestCreateScopes(t *testing.T) {
	const expected = "workers-scripts.edit zone-access.write zone.read dns.read workers-scripts.admin workers-routes.write"
	config := managementConfig(ManagementGrant{ClientID: "example-client", Create: true})

	target, err := url.Parse(config.AuthCodeURL("test"))
	if err != nil {
		t.Fatal(err)
	}

	if got := target.Query().Get("scope"); got != expected {
		t.Fatal("新規構築のスコープ", got)
	}
}

func TestDeclinedRoutes(t *testing.T) {
	grant := ManagementGrant{ClientID: "example-client", Create: true}

	config := managementConfig(grant)
	if granted(config.Scopes, "workers-scripts.admin zone-access.write workers-scripts.edit zone.read dns.read") {
		t.Fatal("ドメインの関連付け権限を辞退しても処理が進みます")
	}
}

func TestDeclinedAdmin(t *testing.T) {
	grant := ManagementGrant{ClientID: "example-client", Create: true}

	config := managementConfig(grant)
	if granted(config.Scopes, "workers-routes.write workers-scripts.edit zone-access.write zone.read dns.read") {
		t.Fatal("Worker の作成権限を辞退しても処理が進みます")
	}
}

func TestEditorGrant(t *testing.T) {
	config := managementConfig(ManagementGrant{ClientID: "example-client"})
	if !granted(config.Scopes, "zone.read dns.read workers-scripts.edit zone-access.write") {
		t.Fatal("既存の4権限で通常更新できません")
	}
}
