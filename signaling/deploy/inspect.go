package main

import (
	"errors"
	"regexp"
	"slices"
	"strings"
)

type oauth struct {
	Enabled      bool `json:"enabled"`
	Registration struct {
		Enabled  bool `json:"enabled"`
		Loopback bool `json:"allow_any_on_loopback"`
	} `json:"dynamic_client_registration"`
}

type app struct {
	OAuth        oauth                  `json:"oauth_configuration"`
	ID           string                 `json:"id,omitempty"`
	Domain       string                 `json:"domain"`
	Name         string                 `json:"name"`
	Type         string                 `json:"type"`
	Duration     string                 `json:"session_duration"`
	Policies     []policy               `json:"policies"`
	Hosts        []string               `json:"self_hosted_domains,omitempty"`
	Destinations []struct{ URI string } `json:"destinations,omitempty"`
}
type route struct{ Hostname, Service, Environment string }
type script struct{ ID string }
type inventory struct {
	records []any
	domains []route
	scripts []script
	apps    []app
}

func matches(domain, host string) bool {
	pattern, _, _ := strings.Cut(strings.ToLower(host), "/")
	expr := strings.ReplaceAll(regexp.QuoteMeta(pattern), "\\*", "[^.]*")
	match, err := regexp.MatchString("^"+expr+"$", domain)
	return err != nil || match
}
func (i inventory) has(name string) bool {
	return slices.ContainsFunc(i.scripts, func(s script) bool { return s.ID == name })
}
func (i inventory) bound(domain string) bool {
	return slices.ContainsFunc(i.domains, func(r route) bool { return r.Hostname == domain })
}
func (i inventory) inspect(c config) (*app, error) {
	bound := i.bound(c.domain)
	if c.policy != "" && !bound {
		return nil, errors.New("既存の配備先が見つかりません")
	}
	for _, r := range i.domains {
		if r.Hostname == c.domain && (r.Service != c.name || r.Environment != "production") {
			return nil, errors.New("別の Worker が使用中です")
		}
		if r.Service == c.name && r.Hostname != c.domain {
			return nil, errors.New("別のドメインが設定されています")
		}
	}
	if !bound && len(i.records) > 0 {
		return nil, errors.New("既存の DNS レコードがあります")
	}
	if !bound && i.has(c.name) {
		return nil, errors.New("同名の Worker があります")
	}
	var existing *app
	for index := range i.apps {
		a := &i.apps[index]
		if a.Domain == c.domain {
			if existing != nil || a.Name != c.name || a.Type != "self_hosted" {
				return nil, errors.New("既存の Access アプリがあります")
			}
			existing = a
		}
		hosts := append([]string{a.Domain}, a.Hosts...)
		for _, dest := range a.Destinations {
			hosts = append(hosts, dest.URI)
		}
		for _, host := range hosts {
			if host == c.domain && a == existing {
				continue
			}
			if matches(c.domain, host) {
				return nil, errors.New("Access のホスト名が重複します")
			}
		}
	}
	if bound && (existing == nil || !i.has(c.name)) {
		return nil, errors.New("配備済みの構成が一致しません")
	}
	return existing, nil
}
func (i inventory) bind(template map[string]any, name, service string, set bool) error {
	template["name"] = name
	if !set {
		return nil
	}
	if len(service) < 2 || !worker.MatchString(service) || service == name {
		return errors.New("配布用には別の Worker を指定してください")
	}
	if !i.has(service) {
		return errors.New("配布用 Worker が見つかりません")
	}
	for _, r := range i.domains {
		if r.Service == service {
			return errors.New("配布用 Worker にカスタムドメインが設定されています")
		}
	}
	template["services"] = []map[string]string{{"binding": "UPDATES", "service": service}}
	return nil
}
