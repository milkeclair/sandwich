package provision

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

type config struct {
	domain, name, policy string
	emails               []string
}

var label = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")
var worker = regexp.MustCompile("^[a-z0-9][a-z0-9_-]*$")
var address = regexp.MustCompile("^[a-zA-Z0-9_'+-][a-zA-Z0-9_+.'-]*@([a-zA-Z0-9][a-zA-Z0-9-]*[.])+[A-Za-z]{2,}$")

func hostname(raw string) (string, error) {
	domain := strings.ToLower(strings.TrimSpace(raw))
	labels := strings.Split(domain, ".")
	if len(labels) < 3 || len(domain) > 253 || slices.ContainsFunc(labels, func(s string) bool { return !label.MatchString(s) }) {
		return "", errors.New("SANDWICH_DOMAIN に専用のサブドメインを指定してください")
	}
	return domain, nil
}
func settings(get func(string) (string, bool)) (config, error) {
	raw, _ := get("SANDWICH_DOMAIN")
	domain, err := hostname(raw)
	if err != nil {
		return config{}, err
	}
	c := config{domain: domain}
	raw, _ = get("SANDWICH_EMAILS")
	for _, part := range strings.Split(raw, ",") {
		email := strings.TrimSpace(part)
		if !address.MatchString(email) || strings.Contains(email, "..") || strings.Contains(email, ".@") || slices.Contains(c.emails, email) {
			return config{}, errors.New("SANDWICH_EMAILS に重複のないメールを指定してください")
		}
		c.emails = append(c.emails, email)
	}
	name, custom := get("SANDWICH_WORKER")
	policy, specified := get("SANDWICH_POLICY")
	if custom || specified {
		if !worker.MatchString(name) {
			return config{}, errors.New("SANDWICH_WORKER が不正です")
		}
		if policy == "" || strings.TrimSpace(policy) != policy {
			return config{}, errors.New("SANDWICH_POLICY が不正です")
		}
		c.name, c.policy = name, policy
	} else {
		c.name = workerName(domain)
	}
	return c, nil
}

type rule struct {
	Email struct {
		Value string `json:"email"`
	} `json:"email"`
}
type policy struct {
	Name       string `json:"name"`
	Decision   string `json:"decision"`
	Precedence int    `json:"precedence"`
	Include    []rule `json:"include"`
	Require    []any  `json:"require,omitempty"`
	Exclude    []any  `json:"exclude,omitempty"`
}

func (c config) application() app {
	p := policy{Name: c.name, Decision: "allow", Precedence: 1}
	for _, email := range c.emails {
		var r rule
		r.Email.Value = email
		p.Include = append(p.Include, r)
	}
	var login oauth
	login.Enabled = true
	login.Registration.Enabled = true
	login.Registration.Loopback = true
	return app{OAuth: login, Type: "self_hosted", Name: c.name, Domain: c.domain, Duration: "24h", Policies: []policy{p}}
}
func (c config) verify(policies []policy) error {
	mismatch := errors.New("Access の許可条件が一致しません")
	if len(policies) != 1 {
		return mismatch
	}
	p := policies[0]
	name := c.policy
	if name == "" {
		name = c.name
	}
	if p.Name != name || p.Decision != "allow" || len(p.Include) != len(c.emails) || len(p.Require)+len(p.Exclude) != 0 {
		return mismatch
	}
	for _, email := range c.emails {
		if !slices.ContainsFunc(p.Include, func(r rule) bool { return email == r.Email.Value }) {
			return mismatch
		}
	}
	return nil
}

func workerName(domain string) string {
	sum := sha256.Sum256([]byte(domain))
	return fmt.Sprintf("sandwich-%x", sum[:8])
}
