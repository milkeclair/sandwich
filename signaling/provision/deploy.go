package provision

import "errors"

func (a api) process(c config) error {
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
	existing, err := i.inspect(c, a.desktop.update)
	if err != nil {
		return err
	}
	return a.provision(c, z, i, existing)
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
