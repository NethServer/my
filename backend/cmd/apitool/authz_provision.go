/*
Copyright (C) 2026 Nethesis S.r.l.
SPDX-License-Identifier: AGPL-3.0-or-later
*/

package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Provisioning is idempotent: anything already in the registry is left alone, so
// the command can be re-run after a partial failure without duplicating orgs or
// burning Logto writes. Orgs and users are created *by* the fixture user named in
// created_by, because that is what places them in the right branch of the
// hierarchy — creating everything as the owner would produce a flat tree and the
// scope layer would prove nothing.
//
// With --adopt, an org or user missing from the registry is first looked up in
// the tenant and taken over when an earlier provision left it there. CI needs
// this: its registry dies with the runner, and recreating the personas on every
// run gives Logto new user ids each time, every one a monthly active user, which
// a dev tenant caps. An adopted user gets a fresh password, since the one that
// was set on it went with the old registry, and whatever no longer matches
// fixture.yml is fixed, since nobody is there to clean up in CI. Opt-in because
// adopting resets the passwords of accounts some other registry may still be
// using, and destroys the copies it does not take over.

type provisioner struct {
	spec       *AuthzSpec
	reg        *Registry
	clients    map[string]*Client
	ownerOrgID string
}

func newProvisioner(spec *AuthzSpec, reg *Registry) *provisioner {
	return &provisioner{spec: spec, reg: reg, clients: map[string]*Client{}}
}

// clientFor logs in once per actor and caches the client.
func (p *provisioner) clientFor(fixtureKey string) (*Client, error) {
	regKey := "owner"
	if fixtureKey != "" && fixtureKey != "owner" {
		regKey = fixtureRegKey(p.spec.Fixture.Prefix, fixtureKey)
	}
	if c, ok := p.clients[regKey]; ok {
		return c, nil
	}
	c, err := loginAs(p.reg, regKey)
	if err != nil {
		return nil, fmt.Errorf("login as %q: %w", regKey, err)
	}
	p.clients[regKey] = c
	return c, nil
}

// resolveOrgID maps a fixture org key to a Logto organization id. "owner"
// resolves to the owner's own organization, read from the owner token.
func (p *provisioner) resolveOrgID(orgKey string) (string, error) {
	if orgKey == "owner" {
		if p.ownerOrgID != "" {
			return p.ownerOrgID, nil
		}
		c, err := p.clientFor("owner")
		if err != nil {
			return "", err
		}
		id := jwtClaimString(c.JWT(), "organization_id")
		if id == "" {
			return "", fmt.Errorf("cannot determine owner organization id from token")
		}
		p.ownerOrgID = id
		return id, nil
	}
	regKey := fixtureRegKey(p.spec.Fixture.Prefix, orgKey)
	org, ok := p.reg.Orgs[regKey]
	if !ok {
		return "", fmt.Errorf("org %q (%s) not provisioned yet", orgKey, regKey)
	}
	return org.LogtoID, nil
}

// adoptOrg returns the Logto id of a fixture org an earlier provision left in
// the tenant, or "" when there is none. The org must sit under the parent the
// fixture gives it: one of the same name elsewhere in the tree would have the
// scope layer prove the wrong hierarchy. Every other copy of the name is
// destroyed, so that the fixture heals itself in CI, where nobody is there to
// clean up: copies under another parent (fixture.yml moved the org) and the
// stale ones the soft-deleting teardown of earlier versions left in Logto,
// which `sync pull` brings back to life.
func (p *provisioner) adoptOrg(fo FixtureOrg, regKey string) (string, error) {
	if p.spec.Fixture.Prefix == "" {
		return "", fmt.Errorf("--adopt needs a fixture prefix: it destroys stale copies by name")
	}
	owner, err := p.clientFor("owner")
	if err != nil {
		return "", err
	}
	matches, err := owner.FindOrgsByName(fo.Type, regKey)
	if err != nil {
		return "", fmt.Errorf("look up org %s: %w", regKey, err)
	}
	parent, err := p.resolveOrgID("owner")
	if err != nil {
		return "", err
	}
	if fo.CreatedBy != "" && fo.CreatedBy != "owner" {
		parent = p.reg.Users[fixtureRegKey(p.spec.Fixture.Prefix, fo.CreatedBy)].OrgID
	}
	keep := pickOrgToAdopt(matches, parent)
	for i, m := range matches {
		if i == keep {
			continue
		}
		if err := owner.DestroyOrg(fo.Type, m.LogtoID); err != nil {
			return "", fmt.Errorf("destroy stale copy %s of org %s: %w", m.LogtoID, regKey, err)
		}
		fmt.Printf("  org    %-26s %-12s %-17s %s (under %s)\n", regKey, fo.Type, "stale, destroyed", m.LogtoID, m.CreatedBy)
	}
	if keep < 0 {
		return "", nil
	}
	return matches[keep].LogtoID, nil
}

// pickOrgToAdopt returns the index of the newest match under parent, or -1.
// The newest is the one most likely to still hold the personas.
func pickOrgToAdopt(matches []OrgMatch, parent string) int {
	keep := -1
	for i, m := range matches {
		if m.CreatedBy != parent {
			continue
		}
		if keep < 0 || parseTime(m.CreatedAt).After(parseTime(matches[keep].CreatedAt)) {
			keep = i
		}
	}
	return keep
}

// parseTime reads an RFC 3339 time, the zero time when it cannot: string
// comparison would misorder fractional seconds of different length.
func parseTime(v string) time.Time {
	t, _ := time.Parse(time.RFC3339Nano, v)
	return t
}

// adoptUser returns the Logto id of a fixture user an earlier provision left in
// the tenant, or "" when there is none, after bringing it in line with
// fixture.yml: the suite asserts on what the fixture says, not on what the
// tenant happens to hold. A user in another organization is destroyed, to be
// created again where it belongs; one with other roles gets the fixture role;
// a suspended one is reactivated. It returns what it changed, for the log.
func (p *provisioner) adoptUser(regKey, email, orgID, role, roleID string) (string, []string, error) {
	owner, err := p.clientFor("owner")
	if err != nil {
		return "", nil, err
	}
	userID, err := owner.FindUserByEmail(email)
	if err != nil {
		return "", nil, fmt.Errorf("look up user %s: %w", regKey, err)
	}
	if userID == "" {
		return "", nil, nil
	}
	st, err := owner.GetUserState(userID)
	if err != nil {
		return "", nil, fmt.Errorf("look up user %s: %w", regKey, err)
	}
	fix := userFixes(st, orgID, role)
	if fix.wrongOrg {
		if err := owner.DestroyUser(userID); err != nil {
			return "", nil, fmt.Errorf("destroy user %s (%s) in organization %s: %w", regKey, userID, st.OrgID, err)
		}
		fmt.Printf("  user   %-26s %-12s %-7s %s (was in %s)\n", regKey, role, "destroyed", userID, st.OrgID)
		return "", nil, nil
	}
	var done []string
	if fix.roles {
		if err := owner.SetUserRoles(userID, []string{roleID}); err != nil {
			return "", nil, fmt.Errorf("user %s: %w", regKey, err)
		}
		done = append(done, fmt.Sprintf("roles %v -> [%s]", st.Roles, role))
	}
	if fix.reactivate {
		if err := owner.ReactivateUser(userID); err != nil {
			return "", nil, fmt.Errorf("user %s: %w", regKey, err)
		}
		done = append(done, "reactivated")
	}
	return userID, done, nil
}

// userDrift is what keeps an existing user from being adopted as it is.
type userDrift struct {
	wrongOrg, roles, reactivate bool
}

func userFixes(st *UserState, orgID, role string) userDrift {
	return userDrift{
		wrongOrg:   st.OrgID != orgID,
		roles:      len(st.Roles) != 1 || st.Roles[0] != role,
		reactivate: st.Suspended,
	}
}

// authzProvision walks the fixture until nothing is left to create. A reseller
// must be created by a user of its distributor, and that user must exist first,
// so orgs and users cannot be provisioned in two separate passes. Rather than
// forcing the spec into a dependency-sorted order, this repeatedly creates
// whatever is currently creatable until it makes no more progress.
func authzProvision(dir string, reg *Registry, flags map[string]string) error {
	spec, err := loadAuthzSpec(dir)
	if err != nil {
		return err
	}
	p := newProvisioner(spec, reg)
	prefix := spec.Fixture.Prefix
	adopt := flags["adopt"] == "true"

	orgReady := func(orgKey string) bool {
		if orgKey == "owner" {
			return true
		}
		_, ok := reg.Orgs[fixtureRegKey(prefix, orgKey)]
		return ok
	}
	actorReady := func(userKey string) bool {
		if userKey == "" || userKey == "owner" {
			return true
		}
		_, ok := reg.Users[fixtureRegKey(prefix, userKey)]
		return ok
	}

	todoOrgs := map[string]bool{}
	for _, fo := range spec.Fixture.Orgs {
		if _, ok := reg.Orgs[fixtureRegKey(prefix, fo.Key)]; !ok {
			todoOrgs[fo.Key] = true
		}
	}
	todoUsers := map[string]bool{}
	for _, fu := range spec.Fixture.Users {
		if existing, ok := reg.Users[fixtureRegKey(prefix, fu.Key)]; ok {
			if len(existing.UserRoles) == 0 {
				existing.UserRoles = []string{fu.Role}
				reg.Users[fixtureRegKey(prefix, fu.Key)] = existing
			}
			continue
		}
		todoUsers[fu.Key] = true
	}
	ensuredPortals := map[string]bool{}
	todoSystems := map[string]bool{}
	for _, fs := range spec.Fixture.Systems {
		if _, ok := reg.Systems[fixtureRegKey(prefix, fs.Key)]; !ok {
			todoSystems[fs.Key] = true
		}
	}
	if err := reg.Save(); err != nil {
		return err
	}
	verb := "create"
	if adopt {
		verb = "adopt or create"
	}
	fmt.Printf("To %s: %d org(s), %d user(s), %d system(s)\n\n",
		verb, len(todoOrgs), len(todoUsers), len(todoSystems))

	for progress := true; progress; {
		progress = false

		for i, fo := range spec.Fixture.Orgs {
			if !todoOrgs[fo.Key] || !actorReady(fo.CreatedBy) {
				continue
			}
			regKey := fixtureRegKey(prefix, fo.Key)
			var logtoID string
			if adopt {
				if logtoID, err = p.adoptOrg(fo, regKey); err != nil {
					return err
				}
			}
			how := "adopted"
			if logtoID == "" {
				client, err := p.clientFor(fo.CreatedBy)
				if err != nil {
					return err
				}
				vat := fo.VAT
				if vat == "" {
					vat = syntheticVAT(i)
				}
				customData := map[string]interface{}{
					"vat":   vat,
					"notes": "authz suite fixture — safe to delete",
				}
				var portals []string
				if fo.Type == "distributor" {
					portals = fixturePortals(fo)
				}
				logtoID, err = client.CreateOrg(fo.Type, regKey, "authz suite fixture", customData, portals)
				if err != nil {
					return fmt.Errorf("create org %s: %w", regKey, err)
				}
				how = "by " + defaultAs(fo.CreatedBy)
			}
			reg.Orgs[regKey] = Org{Type: fo.Type, LogtoID: logtoID, Name: regKey, CreatedAt: time.Now().UTC()}
			if err := reg.Save(); err != nil {
				return err
			}
			delete(todoOrgs, fo.Key)
			progress = true
			fmt.Printf("  org    %-26s %-12s %-17s %s\n", regKey, fo.Type, how, logtoID)
		}

		// Distributor portal lists must match the spec on fixtures that already
		// existed before the list was introduced (or whose spec changed): the
		// apps layer derives its expectations from fixture.yml, so the live
		// distributor has to carry the same list.
		for _, fo := range spec.Fixture.Orgs {
			if fo.Type != "distributor" || todoOrgs[fo.Key] || ensuredPortals[fo.Key] {
				continue
			}
			regKey := fixtureRegKey(prefix, fo.Key)
			org, ok := reg.Orgs[regKey]
			if !ok {
				continue
			}
			client, err := p.clientFor("owner")
			if err != nil {
				return err
			}
			if err := client.SetDistributorThirdPartyApps(org.LogtoID, fixturePortals(fo)); err != nil {
				return fmt.Errorf("set portals on %s: %w", regKey, err)
			}
			ensuredPortals[fo.Key] = true
			fmt.Printf("  org    %-26s portals %s\n", regKey, strings.Join(fixturePortals(fo), ","))
		}

		for _, fu := range spec.Fixture.Users {
			if !todoUsers[fu.Key] || !orgReady(fu.Org) || !actorReady(fu.CreatedBy) {
				continue
			}
			regKey := fixtureRegKey(prefix, fu.Key)
			orgID, err := p.resolveOrgID(fu.Org)
			if err != nil {
				return err
			}
			client, err := p.clientFor(fu.CreatedBy)
			if err != nil {
				return err
			}
			email := renderEmail(spec.Fixture.EmailTemplate, fu.Key)
			roles, err := client.GetRoles()
			if err != nil {
				return err
			}
			roleID, ok := roles[fu.Role]
			if !ok {
				return fmt.Errorf("user %s: role %q not exposed by GET /roles", regKey, fu.Role)
			}
			var userID string
			how := "adopted"
			if adopt {
				var fixed []string
				if userID, fixed, err = p.adoptUser(regKey, email, orgID, fu.Role, roleID); err != nil {
					return err
				}
				if len(fixed) > 0 {
					how = "adopted, " + strings.Join(fixed, ", ")
				}
			}
			if userID == "" {
				userID, err = client.CreateUser(email, "authz "+fu.Key, "", orgID, []string{roleID})
				if err != nil {
					return fmt.Errorf("create user %s: %w", regKey, err)
				}
				how = "created"
			}
			pw, err := generatePassword()
			if err != nil {
				return err
			}
			if err := client.ResetPassword(userID, pw); err != nil {
				return fmt.Errorf("user %s %s (%s) but password reset failed: %w", regKey, how, userID, err)
			}
			orgRole, orgName := "owner", "owner"
			if fu.Org != "owner" {
				o := reg.Orgs[fixtureRegKey(prefix, fu.Org)]
				orgRole, orgName = o.Type, o.Name
			}
			reg.Users[regKey] = User{
				Email: email, Password: pw, LogtoID: userID,
				OrgRole: orgRole, UserRoles: []string{fu.Role},
				OrgID: orgID, OrgName: orgName, CreatedAt: time.Now().UTC(),
			}
			if err := reg.Save(); err != nil {
				return err
			}
			delete(todoUsers, fu.Key)
			progress = true
			fmt.Printf("  user   %-26s %-12s %-7s in %s\n", regKey, fu.Role, how, orgName)
		}

		for _, fs := range spec.Fixture.Systems {
			if !todoSystems[fs.Key] || !orgReady(fs.Org) {
				continue
			}
			regKey := fixtureRegKey(prefix, fs.Key)
			orgID, err := p.resolveOrgID(fs.Org)
			if err != nil {
				return err
			}
			client, err := p.clientFor("owner")
			if err != nil {
				return err
			}
			id, key, secret, err := client.CreateSystem(regKey, orgID)
			if err != nil {
				return fmt.Errorf("create system %s: %w", regKey, err)
			}
			if fs.Register {
				if _, err := client.RegisterSystem(secret); err != nil {
					return fmt.Errorf("system %s created but registration failed: %w", regKey, err)
				}
			}
			orgName := fs.Org
			if fs.Org != "owner" {
				orgName = reg.Orgs[fixtureRegKey(prefix, fs.Org)].Name
			}
			reg.Systems[regKey] = System{
				Name: regKey, ID: id, SystemKey: key, Secret: secret,
				OrgID: orgID, OrgName: orgName, CreatedAt: time.Now().UTC(),
			}
			if err := reg.Save(); err != nil {
				return err
			}
			delete(todoSystems, fs.Key)
			progress = true
			fmt.Printf("  system %-26s in %-16s registered=%v\n", regKey, orgName, fs.Register)
		}
	}

	if len(todoOrgs)+len(todoUsers)+len(todoSystems) > 0 {
		return fmt.Errorf("could not resolve dependencies for orgs=%v users=%v systems=%v "+
			"(a created_by refers to a user that is never created?)",
			keysOf(todoOrgs), keysOf(todoUsers), keysOf(todoSystems))
	}

	fmt.Println("\nFixture ready. Next: apitool authz personas   (verifies token permissions match config.yml)")
	return nil
}

func keysOf(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// authzTeardown removes the fixture in reverse dependency order. Users and
// orgs are destroyed rather than soft-deleted: a later provision can reuse the
// same email addresses, and no organization is left in Logto for `sync pull` to
// bring back; pass --soft to keep them recoverable.
func authzTeardown(dir string, reg *Registry, flags map[string]string) error {
	spec, err := loadAuthzSpec(dir)
	if err != nil {
		return err
	}
	if flags["yes"] != "true" {
		return fmt.Errorf("this deletes every %q fixture org, user and system — re-run with --yes", spec.Fixture.Prefix)
	}
	hard := flags["soft"] != "true"
	prefix := spec.Fixture.Prefix
	client, err := loginAs(reg, "owner")
	if err != nil {
		return err
	}

	fmt.Println("=== Systems ===")
	for _, fs := range spec.Fixture.Systems {
		regKey := fixtureRegKey(prefix, fs.Key)
		s, ok := reg.Systems[regKey]
		if !ok {
			continue
		}
		if err := client.DeleteSystem(s.ID); err != nil {
			fmt.Printf("  %-28s FAILED: %v\n", regKey, err)
			continue
		}
		delete(reg.Systems, regKey)
		fmt.Printf("  %-28s deleted\n", regKey)
	}
	if err := reg.Save(); err != nil {
		return err
	}

	fmt.Println("\n=== Users ===")
	for i := len(spec.Fixture.Users) - 1; i >= 0; i-- {
		regKey := fixtureRegKey(prefix, spec.Fixture.Users[i].Key)
		u, ok := reg.Users[regKey]
		if !ok {
			continue
		}
		var err error
		if hard {
			err = client.DestroyUser(u.LogtoID)
		} else {
			err = client.DeleteUser(u.LogtoID)
		}
		if err != nil {
			fmt.Printf("  %-28s FAILED: %v\n", regKey, err)
			continue
		}
		delete(reg.Users, regKey)
		fmt.Printf("  %-28s removed\n", regKey)
	}
	if err := reg.Save(); err != nil {
		return err
	}

	fmt.Println("\n=== Organizations ===")
	for i := len(spec.Fixture.Orgs) - 1; i >= 0; i-- {
		fo := spec.Fixture.Orgs[i]
		regKey := fixtureRegKey(prefix, fo.Key)
		o, ok := reg.Orgs[regKey]
		if !ok {
			continue
		}
		var err error
		if hard {
			err = client.DestroyOrg(fo.Type, o.LogtoID)
		} else {
			err = client.DeleteOrg(fo.Type, o.LogtoID)
		}
		if err != nil {
			fmt.Printf("  %-28s FAILED: %v\n", regKey, err)
			continue
		}
		delete(reg.Orgs, regKey)
		fmt.Printf("  %-28s removed\n", regKey)
	}
	return reg.Save()
}

// syntheticVAT produces a distinct, well-formed 12-digit VAT per fixture org.
// Real validation only checks shape for these test entities.
func syntheticVAT(i int) string {
	return fmt.Sprintf("9%011d", 90000000000+int64(i))[:12]
}

func renderEmail(template, key string) string {
	if template == "" {
		template = "authz+{key}@example.com"
	}
	return strings.ReplaceAll(template, "{key}", key)
}

// fixturePortals is the portal list fixture.yml grants a distributor, never
// nil: an unset list is "no portal", which is what the API stores as well.
func fixturePortals(fo FixtureOrg) []string {
	if fo.ThirdPartyApps == nil {
		return []string{}
	}
	return fo.ThirdPartyApps
}
