package adoption

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tvproductions/gzglite/internal/bundle"
	"github.com/tvproductions/gzglite/internal/change"
	"github.com/tvproductions/gzglite/internal/vendor"
	"github.com/tvproductions/gzglite/internal/worktree"
)

func skillFixture(t *testing.T, r *bundle.Release, p *bundle.Payload) Selection {
	// This synthetic component pin belongs to a distinct fixture payload.
	p.Digest = strings.Repeat("d", 64)
	r.PayloadSHA256 = p.Digest
	home := t.TempDir()
	for _, key := range []string{"HOME", "USERPROFILE", "CODEX_HOME", "CLAUDE_CONFIG_DIR"} {
		t.Setenv(key, home)
	}
	src := t.TempDir()
	put(t, filepath.Join(src, "skills/example/SKILL.md"), "---\nname: example\nmetadata:\n  govzero-version: 1.0.0\n---\n")
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=Example", "-c", "user.email=test@example.invalid", "commit", "-qm", "example"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = src
		if b, e := cmd.CombinedOutput(); e != nil {
			t.Fatal(string(b), e)
		}
	}
	snap, e := vendor.Resolve(t.Context(), vendor.Source{Directory: src}, "")
	if e != nil {
		t.Fatal(e)
	}
	for i, c := range p.Components {
		if c.Name == "gz-skills" {
			p.Components[i].Revision = snap.Revision
		}
	}
	return Selection{SkillSource: "vendor", Skills: []string{"example"}, Snapshot: &snap}
}

func reviewSkills(t *testing.T, tree worktree.Tree, build func() (change.Plan, error), apply bool) string {
	t.Helper()
	p, e := build()
	if e != nil || len(p.Findings) > 0 {
		t.Fatal(e, p.Findings)
	}
	token, e := p.Fingerprint(tree)
	if e != nil || token == "" {
		t.Fatal(e)
	}
	if apply {
		if _, e = (change.Engine{Tree: tree}).Apply(t.Context(), token, build); e != nil {
			t.Fatal(e)
		}
	}
	return token
}

func TestTwoHostSwitchAndRecovery(t *testing.T) {
	tree, r, p := earlier(t)
	s := skillFixture(t, &r, &p)
	build := func() (change.Plan, error) { return Freshen(tree, r, p, s) }
	put(t, filepath.Join(tree.Root, "keep.txt"), "orchard")
	put(t, filepath.Join(tree.Root, ".claude/settings.local.json"), "{}")
	before := map[string]change.Identity{}
	for _, path := range []string{".claude", ".codex", ".agents", ".gzglite", vendor.Lock, "keep.txt"} {
		img, e := change.Capture(tree, path)
		if e != nil {
			t.Fatal(e)
		}
		before[path] = img.Identity()
	}
	engine := change.Engine{Tree: tree}
	token := reviewSkills(t, tree, build, false)
	ctx := interruptAtJournal{context.Background(), filepath.Join(tree.Root, vendor.Lock)}
	if _, e := engine.Apply(ctx, token, build); e == nil {
		t.Fatal("did not interrupt")
	}
	pending, e := engine.Pending()
	if e != nil || pending.State != "pending" || pending.Operation != "freshen" {
		t.Fatal(e, pending)
	}
	for _, path := range []string{".claude", ".codex", ".agents", vendor.Lock} {
		i, e := change.Capture(tree, path)
		if e != nil || before[path] == i.Identity() {
			t.Fatal(path, e)
		}
	}
	verifySwitch(t, tree, p)
	restore, e := engine.Recover(t.Context(), "freshen", "")
	if e != nil || restore.Fingerprint == "" {
		t.Fatal(e, restore)
	}
	if _, e := engine.Recover(t.Context(), "freshen", restore.Fingerprint); e != nil {
		t.Fatal(e)
	}
	for path, want := range before {
		i, e := change.Capture(tree, path)
		if e != nil || i.Identity() != want {
			t.Fatal(path, e)
		}
	}
	token = reviewSkills(t, tree, build, false)
	put(t, filepath.Join(tree.Root, ".claude/settings.local.json"), "{ }")
	if _, e := engine.Apply(t.Context(), token, build); e == nil {
		t.Fatal("stale approval accepted")
	}
	reviewSkills(t, tree, build, true)
	verifySwitch(t, tree, p)
	s = Selection{}
	plan, e := build()
	if e != nil || len(plan.Changes)+len(plan.Findings) != 0 {
		t.Fatal(e, plan.Findings, plan.Changes)
	}
	s.SkillSource = "native"
	plan, e = build()
	if e != nil || len(plan.Findings) == 0 {
		t.Fatal("accepted duplicate", e)
	}
	if e := os.Remove(filepath.Join(tree.Root, vendor.Lock)); e != nil {
		t.Fatal(e)
	}
	plan, e = build()
	if e != nil || len(plan.Findings) == 0 {
		t.Fatal("deleting only lock hid discoverable copies", e)
	}
	for _, path := range []string{".agents/skills/example", ".claude/skills/example"} {
		if e := os.RemoveAll(filepath.Join(tree.Root, path)); e != nil {
			t.Fatal(e)
		}
	}
	reviewSkills(t, tree, build, true)
}

func verifySwitch(t *testing.T, tree worktree.Tree, p bundle.Payload) {
	t.Helper()
	report, e := vendor.Status(tree, vendor.Lock)
	if e != nil || len(report.Skills) != 2 {
		t.Fatal(report, e)
	}
	for i, h := range []string{"codex", "claude"} {
		entry := report.Skills[i]
		if entry.State != "current" || entry.InstalledPath != []string{".agents/skills/example", ".claude/skills/example"}[i] {
			t.Fatal(entry)
		}
		img, e := change.Capture(tree, hostPaths[h])
		if e != nil {
			t.Fatal(e)
		}
		doc, e := parseNative(h, img.Data)
		if e != nil {
			t.Fatal(e)
		}
		for name, want := range map[string]bool{"gz-skills": false, "gzglite": true, "superpowers": true} {
			key := name + "@" + p.Marketplace
			var got any
			if h == "codex" {
				got = doc["plugins"].(map[string]any)[key].(map[string]any)["enabled"]
			} else {
				got = doc["enabledPlugins"].(map[string]any)[key]
			}
			if got != want {
				t.Fatal(key, got)
			}
		}
	}
	for _, c := range p.Components {
		if c.Name == "gz-skills" && !c.EnabledByDefault {
			t.Fatal("payload mutated")
		}
	}
}

func TestSwitchRefusesDiscoveryConflict(t *testing.T) {
	tree, r, p := fixture(t)
	s := skillFixture(t, &r, &p)
	s.Hosts = []string{"codex"}
	build := func() (change.Plan, error) { return Configure(tree, r, p, s) }
	user := filepath.Join(os.Getenv("CODEX_HOME"), "config.toml")
	put(t, user, "[plugins.'gz-skills@other']\nenabled=true\n")
	plan, e := build()
	if e != nil || len(plan.Findings) == 0 {
		t.Fatal("inherited", e)
	}
	put(t, user, "[plugins.'gz-skills@"+p.Marketplace+"']\nenabled=true\n")
	reviewSkills(t, tree, build, true)
	s.Hosts = append(s.Hosts, "claude")
	build = func() (change.Plan, error) { return Freshen(tree, r, p, s) }
	plan, e = Freshen(tree, r, p, Selection{Hosts: s.Hosts})
	if e != nil || len(plan.Findings) == 0 {
		t.Fatal("new host without selection", e)
	}
	reviewSkills(t, tree, build, true)
	verifySwitch(t, tree, p)
	if b, e := os.ReadFile(user); e != nil || string(b) != "[plugins.'gz-skills@"+p.Marketplace+"']\nenabled=true\n" {
		t.Fatal("user settings changed", e)
	}
	put(t, filepath.Join(tree.Root, ".agents/skills/example/SKILL.md"), "edited")
	plan, e = Freshen(tree, r, p, Selection{})
	if e != nil || len(plan.Findings) == 0 {
		t.Fatal("edited", e)
	}
}

func TestMigrateSkillSource(t *testing.T) {
	tree, r, p := fixture(t)
	s := skillFixture(t, &r, &p)
	reviewSkills(t, tree, func() (change.Plan, error) {
		return vendor.PlanInstall(tree, *s.Snapshot, s.Skills, vendor.Discovery{"agents": vendor.Clear})
	}, true)
	put(t, filepath.Join(tree.Root, ".skills-first/bundle.lock.json"), strings.Replace(orchardLock, "{", `{"skill_source":"vendor",`, 1))
	build := func() (change.Plan, error) { return Migrate(tree, r, p, Selection{}) }
	reviewSkills(t, tree, build, true)
	i, _ := change.Capture(tree, LockPath)
	l, e := DecodeLock(i.Data)
	if e != nil || l.SkillSource != "vendor" {
		t.Fatal(l, e)
	}
}

func TestMigrateSkillSourceInference(t *testing.T) {
	tree, r, p := fixture(t)
	s := skillFixture(t, &r, &p)
	reviewSkills(t, tree, func() (change.Plan, error) {
		return vendor.PlanInstall(tree, *s.Snapshot, s.Skills, vendor.Discovery{"claude": vendor.Clear})
	}, true)
	legacy := filepath.Join(tree.Root, ".skills-first/bundle.lock.json")
	put(t, legacy, orchardLock)
	build := func() (change.Plan, error) { return Migrate(tree, r, p, Selection{}) }
	lock, _ := change.Capture(tree, vendor.Lock)
	dir, _ := change.Capture(tree, ".claude/skills")
	file := filepath.Join(tree.Root, ".claude/skills/example/SKILL.md")
	blocked := func() {
		t.Helper()
		plan, e := build()
		if e != nil || len(plan.Findings) == 0 || len(plan.Changes) > 0 {
			t.Fatal(e, plan.Findings)
		}
	}
	put(t, file, "manual edit")
	blocked()
	if e := os.Remove(file); e != nil {
		t.Fatal(e)
	}
	blocked()
	put(t, file, string(dir.Children["example"].Children["SKILL.md"].Data))
	put(t, legacy, strings.Replace(orchardLock, "{", `{"skill_source":"native",`, 1))
	blocked()
	put(t, legacy, orchardLock)
	settings := filepath.Join(tree.Root, hostPaths["claude"])
	put(t, settings, `{"enabledPlugins":{"gz-skills@somewhere":true}}`)
	blocked()
	put(t, settings, "{}")
	reviewSkills(t, tree, build, true)
	after, _ := change.Capture(tree, vendor.Lock)
	skills, _ := change.Capture(tree, ".claude/skills")
	if after.Identity() != lock.Identity() || skills.Identity() != dir.Identity() {
		t.Fatal("changed vendor files")
	}
	img, _ := change.Capture(tree, LockPath)
	l, e := DecodeLock(img.Data)
	if e != nil || l.SkillSource != "vendor" || strings.Join(l.Hosts, ",") != "claude" {
		t.Fatal(e, l)
	}
}

func TestSwitchRefusesUnpinnedExistingCopy(t *testing.T) {
	tree, r, p := fixture(t)
	s := skillFixture(t, &r, &p)
	other := *s.Snapshot
	other.Revision = strings.Repeat("b", 40)
	reviewSkills(t, tree, func() (change.Plan, error) {
		return vendor.PlanInstall(tree, other, s.Skills, vendor.Discovery{"agents": vendor.Clear})
	}, true)
	s.Hosts = []string{"codex"}
	plan, e := Configure(tree, r, p, s)
	if e != nil || len(plan.Findings) == 0 {
		t.Fatal("accepted different provenance", e)
	}
}

func TestSwitchNativeRefusesInheritedDuplicateAfterPreview(t *testing.T) {
	for _, h := range []string{"codex", "claude"} {
		t.Run(h, func(t *testing.T) {
			tree, r, p := fixture(t)
			s := skillFixture(t, &r, &p)
			s.Hosts = []string{h}
			user := filepath.Join(os.Getenv("HOME"), filepath.Base(hostPaths[h]))
			intended := "gz-skills@" + p.Marketplace
			inherited := `{"enabledPlugins":{"` + intended + `":true}}`
			duplicate := `{"enabledPlugins":{"` + intended + `":true,"gz-skills@other":true}}`
			if h == "codex" {
				inherited = "[plugins.'" + intended + "']\nenabled=true\n"
				duplicate = inherited + "[plugins.'gz-skills@other']\nenabled=true\n"
			}
			put(t, user, inherited)
			reviewSkills(t, tree, func() (change.Plan, error) { return Configure(tree, r, p, s) }, true)
			for _, path := range []string{"." + surface(h) + "/skills/example", vendor.Lock} {
				if e := os.RemoveAll(filepath.Join(tree.Root, path)); e != nil {
					t.Fatal(e)
				}
			}
			build := func() (change.Plan, error) { return Freshen(tree, r, p, Selection{SkillSource: "native"}) }
			token := reviewSkills(t, tree, build, false)
			before := map[string]change.Identity{}
			for _, path := range []string{".gzglite", ".claude", ".codex", ".agents", vendor.Lock} {
				img, e := change.Capture(tree, path)
				if e != nil {
					t.Fatal(e)
				}
				before[path] = img.Identity()
			}
			put(t, user, duplicate)
			if _, e := (change.Engine{Tree: tree}).Apply(t.Context(), token, build); e == nil {
				t.Fatal("applied beside inherited duplicate")
			}
			plan, e := build()
			if e != nil || len(plan.Changes) != 0 || !strings.Contains(strings.Join(plan.Findings, " "), "gz-skills@other") {
				t.Fatal(e, plan.Findings)
			}
			for path, want := range before {
				img, e := change.Capture(tree, path)
				if e != nil || img.Identity() != want {
					t.Fatal(path, e)
				}
			}
			if data, e := os.ReadFile(user); e != nil || string(data) != duplicate {
				t.Fatal("changed inherited settings", e)
			}
		})
	}
}

func TestVendorStatusDrift(t *testing.T) {
	tree, r, p := fixture(t)
	s := skillFixture(t, &r, &p)
	s.Hosts = []string{"codex", "claude"}
	reviewSkills(t, tree, func() (change.Plan, error) { return Configure(tree, r, p, s) }, true)
	if got, err := BoundedStatus(tree, r, 65536); err != nil || got.State != "adopted" {
		t.Fatal(got, err)
	}
	const path = ".agents/skills/example"
	file := filepath.Join(tree.Root, path, "SKILL.md")
	put(t, file, "edited")
	checkDrift(t, tree, r, path)
	put(t, file, strings.Repeat("a", 65537))
	if _, err := BoundedStatus(tree, r, 65536); err == nil {
		t.Error("ignored oversized skill")
	}
	if err := os.RemoveAll(filepath.Join(tree.Root, path)); err != nil {
		t.Fatal(err)
	}
	checkDrift(t, tree, r, path)
	if err := os.Remove(filepath.Join(tree.Root, vendor.Lock)); err != nil {
		t.Fatal(err)
	}
	checkDrift(t, tree, r, vendor.Lock)
}
