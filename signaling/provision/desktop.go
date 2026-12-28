package provision

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

const resume = "/v2/resume"

type destination struct {
	URI       string     `json:"uri"`
	Type      string     `json:"type"`
	Overrides []override `json:"overrides"`
}
type override struct {
	Path     string `json:"path_pattern"`
	Behavior string `json:"behavior"`
}

func (c config) destination() destination {
	return destination{URI: c.domain, Type: "public", Overrides: []override{{Path: resume, Behavior: "public"}}}
}

func (c config) checkAccess(found app) error {
	if found.Domain != c.domain || found.Name != c.name || found.Type != "self_hosted" || len(found.Destinations) != 1 {
		return errors.New("Access の対象ホストを確認してください")
	}
	login := found.OAuth
	if !login.Enabled || !login.Registration.Enabled || !login.Registration.Loopback {
		return errors.New("Access の Managed OAuth、動的登録、ループバックを有効にしてください")
	}
	dst := found.Destinations[0]
	if dst.URI != c.domain || dst.Type != "public" || len(dst.Overrides) != 1 || dst.Overrides[0] != c.destination().Overrides[0] {
		return errors.New("Access の公開パスを /v2/resume の完全一致だけにしてください")
	}
	return nil
}

// Site は管理者が配備前に指定した対象を保つ。
type Site struct {
	config config
	update bool
}

func Plan(domain, emails string, update bool) (Site, error) {
	if update {
		host, err := hostname(domain)
		if err != nil {
			return Site{}, errors.New("更新する仲介サーバーのホスト名を確認してください")
		}
		return Site{config: config{domain: host, name: workerName(host)}, update: true}, nil
	}
	c, err := settings(domain, emails)
	if err != nil {
		return Site{}, errors.New("専用のホスト名と、カンマで区切った許可メールを確認してください")
	}
	return Site{config: c, update: update}, nil
}

type bundle struct {
	ctx    context.Context
	update bool
	worker Worker
}

func (s Site) Deploy(ctx context.Context, token string, worker Worker) error {
	if token == "" || s.config.domain == "" || !worker.valid() {
		return errors.New("配備に必要な設定を確認してください")
	}
	a := api{token: token, http: client(), desktop: &bundle{ctx: ctx, update: s.update, worker: worker}}
	return a.process(s.config)
}

func (a api) provision(c config, z zone, i inventory, found *app) error {
	update := a.desktop.update
	if update && found == nil || !update && i.bound(c.domain) {
		return errors.New("新規構築と更新の選択を確認してください")
	}
	account := "/accounts/" + z.Account.ID
	apps := z.accessApps()
	if found == nil {
		spec := c.application()
		spec.Destinations = []destination{c.destination()}
		found = &app{}
		if err := a.request(http.MethodPost, apps, spec, found); err != nil {
			return err
		}
	}
	if found.ID == "" {
		return errors.New("Access アプリを確認できません")
	}
	path := apps + "/" + url.PathEscape(found.ID)
	var current app
	if err := a.request(http.MethodGet, path, nil, &current); err != nil {
		return err
	}
	if err := c.checkAccess(current); err != nil {
		return err
	}
	var policies []policy
	if err := a.request(http.MethodGet, path+"/policies", nil, &policies); err != nil {
		return err
	}
	exists := i.has(c.name)
	if exists && !update {
		// 再開時は今回の入力と既存 Worker の両方を Access と照合する。
		if err := c.verify(policies); err != nil {
			return err
		}
	}
	if exists {
		emails, err := a.currentEmails(account + "/workers/scripts/" + c.name)
		if err != nil {
			return err
		}
		c.emails = emails
	}
	if err := c.verify(policies); err != nil {
		return err
	}

	if err := a.upload(c, account, exists); err != nil {
		return err
	}
	if err := a.attach(c, z, i); err != nil {
		return fmt.Errorf("Worker は作成済みです。ドメインの関連付けを確認し「新規構築」で再試行してください。%w", err)
	}
	return nil
}

func Verify(ctx context.Context, raw, expected string) error {
	domain, err := hostname(raw)
	if err != nil {
		return err
	}
	h := client()
	h.Transport = probeTransport{ctx: ctx}
	for attempt := 0; attempt < 3; attempt++ {
		if verify(domain, h, expected) == nil {
			return nil
		}
		if attempt < 2 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(1<<attempt) * time.Second):
			}
		}
	}
	return errors.New("DNS・証明書の反映と Access の保護範囲を確認し、再検査してください")
}

type probeTransport struct{ ctx context.Context }

func (t probeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return http.DefaultTransport.RoundTrip(req.WithContext(t.ctx))
}
