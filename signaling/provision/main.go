package provision

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func Run(args []string) error {
	if len(args) != 1 {
		return errors.New("check、deploy または verify を指定してください")
	}
	switch args[0] {
	case "verify":
		return verify(os.Getenv("SANDWICH_DOMAIN"), client())
	case "check", "deploy":
		c, err := settings(os.LookupEnv)
		if err != nil {
			return err
		}
		token := os.Getenv("CLOUDFLARE_API_TOKEN")
		if token == "" {
			return errors.New("CLOUDFLARE_API_TOKEN が必要です")
		}
		return (api{token: token, http: client()}).process(c, args[0] == "deploy")
	default:
		return errors.New("不明な処理です")
	}
}
func (a api) process(c config, deploy bool) error {
	z, err := a.find(c.domain)
	if err != nil {
		return err
	}
	account := "/accounts/" + z.Account.ID
	apps := account + "/access/apps"
	domains := account + "/workers/domains"
	dns := "/zones/" + z.ID + "/dns_records?name=" + c.domain
	var i inventory
	for _, query := range []struct {
		path   string
		result any
	}{{dns, &i.records}, {domains, &i.domains}, {account + "/workers/scripts", &i.scripts}, {apps + "?per_page=100", &i.apps}} {
		if err := a.request("GET", query.path, nil, query.result); err != nil {
			return err
		}
	}
	existing, err := i.inspect(c, a.desktop != nil && a.desktop.update)
	if err != nil {
		return err
	}
	if a.desktop != nil {
		return a.provision(c, z, i, existing)
	}
	raw, err := os.ReadFile("wrangler.json")
	if err != nil {
		return err
	}
	var template map[string]any
	if err := json.Unmarshal(raw, &template); err != nil || template == nil {
		return errors.New("wrangler.json が不正です")
	}
	service, set := os.LookupEnv("SANDWICH_UPDATES")
	if err := i.bind(template, c.name, service, set); err != nil {
		return err
	}
	if existing == nil && deploy {
		existing = &app{}
		if err := a.request("POST", apps, c.application(), existing); err != nil {
			return err
		}
	}
	if existing != nil {
		if existing.ID == "" {
			return errors.New("Access アプリを特定できません")
		}
		var policies []policy
		if err := a.request("GET", apps+"/"+existing.ID+"/policies", nil, &policies); err != nil {
			return err
		}
		if err := c.verify(policies); err != nil {
			return err
		}
	}
	fmt.Println("配備先の照合に成功しました。Worker 名は", c.name)
	if !deploy {
		return nil
	}
	if err := c.publish(template, z.Account.ID); err != nil {
		return err
	}
	return a.attach(c, z, i)
}
func (a api) attach(c config, z zone, i inventory) error {
	domains := "/accounts/" + z.Account.ID + "/workers/domains"
	dns := "/zones/" + z.ID + "/dns_records?name=" + c.domain
	if i.bound(c.domain) {
		return nil
	}
	if err := a.request("GET", dns, nil, &i.records); err != nil {
		return err
	}
	if err := a.request("GET", domains, nil, &i.domains); err != nil {
		return err
	}
	if len(i.records) != 0 || i.bound(c.domain) {
		return errors.New("配備中にホスト名の状態が変わりました")
	}
	return a.request("PUT", domains, map[string]string{"hostname": c.domain, "service": c.name, "environment": "production", "zone_id": z.ID}, nil)
}
func (c config) publish(template map[string]any, account string) error {
	// Wrangler は設定ファイルを基準に相対パスを解決する。
	f, err := os.CreateTemp(".", ".worker-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(template)
	if closeErr := f.Close(); closeErr != nil {
		return closeErr
	}
	if err != nil {
		return err
	}
	cmd := exec.Command("./node_modules/.bin/wrangler", "deploy", "--config", f.Name(), "--var", "EMAIL:"+strings.Join(c.emails, ","))
	cmd.Env = append(os.Environ(), "CLOUDFLARE_ACCOUNT_ID="+account)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if cmd.Run() != nil {
		return errors.New("Worker の配備に失敗しました")
	}
	fmt.Printf("配備先 https://%s/\n", c.domain)
	return nil
}
