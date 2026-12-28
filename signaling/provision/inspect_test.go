package provision

import (
	"slices"
	"strings"
	"testing"
)

const host = "desk.example.org"

func sample() config {
	return config{domain: host, name: "desk", emails: []string{"a@example.org", "b@example.org"}}
}
func live(c config) inventory {
	return inventory{records: []any{1}, domains: []route{{host, c.name, "production"}}, scripts: []script{{c.name}}, apps: []app{c.application()}}
}
func rejected(t *testing.T, i inventory, reason string) {
	t.Helper()
	_, err := i.inspect(sample(), false)
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Fatal(err)
	}
}
func TestNew(t *testing.T) {
	a, e := (inventory{}).inspect(sample(), false)
	if a != nil || e != nil {
		t.Fatal(a, e)
	}
}
func TestExisting(t *testing.T) {
	c := sample()
	i := live(c)
	a, e := i.inspect(c, false)
	if a != &i.apps[0] || e != nil {
		t.Fatal(a, e)
	}
}
func TestAllowed(t *testing.T) {
	r := sample().application().Policies[0].Include
	if len(r) != 2 || r[0].Email.Value != "a@example.org" || r[1].Email.Value != "b@example.org" {
		t.Fatal(r)
	}
}
func TestDNS(t *testing.T)      { rejected(t, inventory{records: []any{1}}, "DNS") }
func TestOccupied(t *testing.T) { rejected(t, inventory{scripts: []script{{"desk"}}}, "同名") }
func TestOther(t *testing.T) {
	rejected(t, inventory{domains: []route{{host, "other", "production"}}}, "別の Worker")
}
func TestWildcard(t *testing.T) {
	rejected(t, inventory{apps: []app{{Domain: "*.example.org"}}}, "重複")
}
func TestPath(t *testing.T) { rejected(t, inventory{apps: []app{{Domain: host + "/admin"}}}, "重複") }
func TestSuffix(t *testing.T) {
	rejected(t, inventory{apps: []app{{Domain: "de*.example.org/admin"}}}, "重複")
}
func TestPrefix(t *testing.T) {
	rejected(t, inventory{apps: []app{{Hosts: []string{"*desk.example.org"}}}}, "重複")
}
func TestMiddle(t *testing.T) {
	rejected(t, inventory{apps: []app{{Destinations: []destination{{URI: "d*k.example.org"}}}}}, "重複")
}
func TestNested(t *testing.T) {
	if matches("desk.dev.example.org", "*.example.org") {
		t.Fatal("別階層")
	}
}
func TestOverlap(t *testing.T) {
	if matches(host, "des*sk.example.org") {
		t.Fatal("固定文字列の重複")
	}
}
func TestOrder(t *testing.T) {
	c := sample()
	p := c.application().Policies
	slices.Reverse(c.emails)
	if e := c.verify(p); e != nil {
		t.Fatal(e)
	}
}
func TestChanged(t *testing.T) {
	c := sample()
	p := c.application().Policies
	c.emails = []string{"other@example.org"}
	if c.verify(p) == nil {
		t.Fatal("許可先が異なる")
	}
}
func TestBypass(t *testing.T) {
	c := sample()
	if c.verify(append(c.application().Policies, policy{Decision: "bypass"})) == nil {
		t.Fatal("追加ポリシー")
	}
}
func legacy() config { c := sample(); c.policy = "Desktop users"; c.name = "desk-production"; return c }
func TestLegacy(t *testing.T) {
	c := legacy()
	i := live(c)
	a, e := i.inspect(c, false)
	if e != nil || a != &i.apps[0] {
		t.Fatal(a, e)
	}
}
func TestNamed(t *testing.T) {
	c := legacy()
	p := c.application().Policies
	p[0].Name = c.policy
	if e := c.verify(p); e != nil {
		t.Fatal(e)
	}
}
func TestMismatch(t *testing.T) {
	c := legacy()
	if c.verify(c.application().Policies) == nil {
		t.Fatal("別のポリシー")
	}
}
func TestMissing(t *testing.T) {
	if _, e := (inventory{}).inspect(legacy(), false); e == nil {
		t.Fatal("配備先なし")
	}
}
