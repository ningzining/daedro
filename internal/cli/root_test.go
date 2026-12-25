package cli

import "testing"

func TestRootHasWebNew(t *testing.T) {
	root := NewRootCmd()

	web, _, err := root.Find([]string{"web"})
	if err != nil {
		t.Fatalf("find web command: %v", err)
	}
	if web.Name() != "web" {
		t.Fatalf("got command %q, want web", web.Name())
	}

	newCmd, _, err := web.Find([]string{"new"})
	if err != nil {
		t.Fatalf("find web new command: %v", err)
	}
	if newCmd.Name() != "new" {
		t.Fatalf("got command %q, want new", newCmd.Name())
	}
	for _, flag := range []string{"module", "go-module", "dir", "no-tidy"} {
		if newCmd.Flags().Lookup(flag) == nil {
			t.Errorf("web new missing flag --%s", flag)
		}
	}

	for _, cmd := range root.Commands() {
		if cmd.Name() == "new" {
			t.Fatal("top-level new command should be removed")
		}
	}
}
