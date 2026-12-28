package provision

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type api struct {
	desktop *bundle
	token   string
	http    *http.Client
}

func (a api) request(method, path string, body, out any) error {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return err
		}
	}
	req, err := http.NewRequest(method, "https://api.cloudflare.com/client/v4"+path, &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	return a.send(req, out)
}
func (a api) send(req *http.Request, out any) error {
	if a.desktop != nil {
		req = req.WithContext(a.desktop.ctx)
	}
	req.Header.Set("Authorization", "Bearer "+a.token)
	r, err := a.http.Do(req)
	if err != nil {
		return errors.New("Cloudflare API と通信できません")
	}
	defer r.Body.Close()
	if r.StatusCode == http.StatusForbidden {
		switch {
		case strings.Contains(req.URL.Path, "/access/apps"):
			return accessDenied(req.Method, r.Body)
		case strings.HasSuffix(req.URL.Path, "/workers/domains") && req.Method == http.MethodPut:
			return fmt.Errorf("Cloudflare がドメインの関連付けを拒否しました（HTTP 403%s）。workers-routes.write を確認してください", errorCode(r.Body))
		case strings.Contains(req.URL.Path, "/workers/scripts/") && req.Method == http.MethodPut:
			scope := "workers-scripts.edit"
			if a.desktop != nil && !a.desktop.update {
				scope = "workers-scripts.admin"
			}
			return fmt.Errorf("Cloudflare が Worker の配備を拒否しました（HTTP 403%s）。%s を確認してください", errorCode(r.Body), scope)
		}
	}
	var reply struct {
		Success bool
		Result  json.RawMessage
		Info    struct {
			Pages int `json:"total_pages"`
		} `json:"result_info"`
	}
	if r.StatusCode/100 != 2 || json.NewDecoder(r.Body).Decode(&reply) != nil || !reply.Success || reply.Info.Pages > 1 || len(reply.Result) == 0 || string(reply.Result) == "null" {
		return fmt.Errorf("Cloudflare %s HTTP %d の結果を照合できません", req.Method, r.StatusCode)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(reply.Result, out)
}

type zone struct {
	ID, Status string
	Account    struct{ ID string }
}

func (a api) find(domain string) (zone, error) {
	labels := strings.Split(domain, ".")
	for len(labels) > 2 {
		labels = labels[1:]
		var zones []zone
		if err := a.request("GET", "/zones?name="+strings.Join(labels, "."), nil, &zones); err != nil {
			return zone{}, err
		}
		if len(zones) == 0 {
			continue
		}
		if len(zones) != 1 || zones[0].Status != "active" || zones[0].Account.ID == "" || zones[0].ID == "" {
			return zone{}, errors.New("ゾーンを確認してください")
		}
		return zones[0], nil
	}
	return zone{}, errors.New("対象のゾーンが見つかりません")
}

// zone-access.write は対象ゾーンの Access API で使う。Workers の管理はアカウント単位。
func (z zone) accessApps() string {
	return "/zones/" + z.ID + "/access/apps"
}

func errorCode(body io.Reader) string {
	var response struct{ Errors []struct{ Code int } }
	detail := ""
	// 応答本文にはドメインやアカウント情報が含まれ得るため、数値コードだけを表示する。
	if json.NewDecoder(io.LimitReader(body, 64<<10)).Decode(&response) == nil && len(response.Errors) > 0 && response.Errors[0].Code > 0 {
		detail = fmt.Sprintf("、コード %d", response.Errors[0].Code)
	}
	return detail
}

func accessDenied(method string, body io.Reader) error {
	return fmt.Errorf("Cloudflare Access が %s を拒否しました（HTTP 403%s）。対象ゾーンと OAuth の zone-access.write 権限を確認してください", method, errorCode(body))
}
