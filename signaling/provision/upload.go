package provision

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"slices"
	"strings"

	"github.com/milkeclair/sandwich/signaling/version"
)

const ownerTag = "sandwich-setup-v1"

type Worker struct {
	Build     string
	Script    string
	Date      string
	Namespace string
	Limit     int
	Period    int
}

func (w Worker) valid() bool {
	return version.Code(w.revision()) != 0 && w.Script != "" && w.Date != "" && w.Namespace != "" && w.Limit > 0 && w.Period > 0
}

func (w Worker) metadata(c config, update bool) map[string]any {
	data := map[string]any{
		"main_module": "index.js", "compatibility_date": w.Date, "tags": []string{ownerTag},
		"bindings": []map[string]any{
			{"type": "plain_text", "name": "REVISION", "text": w.revision()},
			{"type": "plain_text", "name": "EMAIL", "text": strings.Join(c.emails, ",")},
			{"type": "durable_object_namespace", "name": "ROOMS", "class_name": "Room"},
			{"type": "ratelimit", "name": "ATTEMPTS", "namespace_id": w.Namespace, "simple": map[string]int{"limit": w.Limit, "period": w.Period}},
		},
	}
	if !update {
		data["migrations"] = map[string]any{"new_tag": "v1", "new_sqlite_classes": []string{"Room"}}
	}
	return data
}

func (w Worker) request(path string, meta map[string]any) (*http.Request, error) {
	var content bytes.Buffer
	writer := multipart.NewWriter(&content)
	raw, err := json.Marshal(meta)
	if err != nil {
		return nil, err
	}
	if err = writer.WriteField("metadata", string(raw)); err != nil {
		return nil, err
	}
	part, err := writer.CreatePart(textproto.MIMEHeader{
		"Content-Disposition": {`form-data; name="index.js"; filename="index.js"`},
		"Content-Type":        {"application/javascript+module"},
	})
	if err != nil {
		return nil, err
	}
	if _, err = part.Write([]byte(w.Script)); err != nil {
		return nil, err
	}
	if err = writer.Close(); err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPut, "https://api.cloudflare.com/client/v4"+path, &content)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req, nil
}

type workerSettings struct {
	Tags     []string `json:"tags"`
	Bindings []struct {
		Name string
		Type string
		Text string
	} `json:"bindings"`
}

func (s workerSettings) managed() bool {
	required := map[string]string{"REVISION": "plain_text", "EMAIL": "plain_text", "ROOMS": "durable_object_namespace", "ATTEMPTS": "ratelimit"}
	if !slices.Equal(s.Tags, []string{ownerTag}) || len(s.Bindings) != len(required) {
		return false
	}
	for _, b := range s.Bindings {
		if kind, ok := required[b.Name]; !ok || kind != b.Type {
			return false
		}
		delete(required, b.Name)
	}
	return len(required) == 0
}
func (a api) upload(c config, account string, update bool) error {
	path := account + "/workers/scripts/" + c.name
	worker := a.desktop.worker
	req, err := worker.request(path, worker.metadata(c, update))
	if err != nil {
		return err
	}
	if err = a.send(req, nil); err != nil {
		return err
	}
	if err := a.request(http.MethodPost, path+"/subdomain", map[string]bool{"enabled": false, "previews_enabled": false}, nil); err != nil {
		action := "新規構築"
		if a.desktop.update {
			action = "同梱版に更新"
		}
		return fmt.Errorf("Worker を配備しました。workers.dev とプレビューの無効化を確認し「%s」で再試行してください", action)
	}
	return nil
}

func (a api) currentEmails(path string) ([]string, error) {
	var current workerSettings
	if err := a.request(http.MethodGet, path+"/settings", nil, &current); err != nil {
		return nil, err
	}
	if !current.managed() {
		return nil, errors.New("アプリから構築した標準構成だけを更新できます")
	}
	for _, b := range current.Bindings {
		if b.Name == "REVISION" {
			if _, allowed := a.desktop.worker.compare(b.Text); !allowed {
				return nil, errors.New("配備済みの版を確認できないか、同梱版より新しいため更新を中止しました")
			}
		}
	}
	for _, b := range current.Bindings {
		if b.Name == "EMAIL" && b.Text != "" {
			emails := strings.Split(b.Text, ",")
			for _, entry := range emails {
				if !address.MatchString(entry) {
					return nil, errors.New("既存の許可メールを確認してください")
				}
			}
			return emails, nil
		}
	}
	return nil, errors.New("既存の許可メールを読み取れません")
}
