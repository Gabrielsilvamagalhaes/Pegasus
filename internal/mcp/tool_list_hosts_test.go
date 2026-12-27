package mcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func openHosts(t *testing.T) *host.Repository {
	t.Helper()
	database := sqlitedb.New(filepath.Join(t.TempDir(), "pegasus.db"), host.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	return host.NewRepository(database)
}

func saveHost(t *testing.T, hosts *host.Repository, name string) host.Host {
	t.Helper()
	saved, err := hosts.Create(context.Background(), host.Details{
		Name: name, Address: "203.0.113.7", Port: 2222, User: "deploy", Tags: []host.Tag{"prod", "web"},
	})
	if err != nil {
		t.Fatalf("Create(%q) error = %v", name, err)
	}
	return saved
}

func setAgentAllowed(t *testing.T, hosts *host.Repository, id host.ID, allowed bool) {
	t.Helper()
	if err := hosts.SetAgentAllowed(context.Background(), id, allowed); err != nil {
		t.Fatalf("SetAgentAllowed(%q, %t) error = %v", id, allowed, err)
	}
}

// listedHosts calls list_hosts and fails if the answer holds anything about a
// host beyond ID, name and tags.
func listedHosts(t *testing.T, agent *mcpsdk.ClientSession) []string {
	t.Helper()
	text := received(t, callListHosts(t, agent))
	for _, private := range []string{"203.0.113.7", "2222", "deploy"} {
		if strings.Contains(text, private) {
			t.Errorf("list_hosts told the agent %q: %s", private, text)
		}
	}
	var answer struct {
		StructuredContent ListHostsOutput `json:"structuredContent"`
	}
	if err := json.Unmarshal([]byte(text), &answer); err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, listed := range answer.StructuredContent.Hosts {
		names = append(names, listed.Name)
		if listed.ID == "" || !slices.Equal(listed.Tags, []host.Tag{"prod", "web"}) {
			t.Errorf("listed %+v, want an ID and the tags prod and web", listed)
		}
	}
	return names
}

func TestAHostThatIsOffNeverAppears(t *testing.T) {
	hosts := openHosts(t)
	agent := serve(t, Setup{Tools: []Tool{NewListHostsTool(hosts)}}).connect(t)
	saveHost(t, hosts, "always-off")
	switched := saveHost(t, hosts, "switched")
	steps := []struct {
		allowed bool
		want    []string
	}{{true, []string{"switched"}}, {false, nil}, {true, []string{"switched"}}, {false, nil}}
	if got := listedHosts(t, agent); len(got) != 0 {
		t.Errorf("list_hosts = %q before any switch was turned on, want nothing", got)
	}
	for number, step := range steps {
		setAgentAllowed(t, hosts, switched.ID, step.allowed)
		if got := listedHosts(t, agent); !slices.Equal(got, step.want) {
			t.Errorf("step %d (allowed = %t): list_hosts = %q, want %q", number, step.allowed, got, step.want)
		}
	}
}

func TestListHostsAnswersListsAndNotNull(t *testing.T) {
	agent := serve(t, Setup{Tools: []Tool{
		NewListHostsTool(&FakeAgentHostLister{Hosts: []host.Host{{ID: "a", Details: host.Details{Name: "bare"}}}}),
	}}).connect(t)
	text := received(t, callListHosts(t, agent))
	if !strings.Contains(text, `"hosts":[{"id":"a","name":"bare","tags":[]}]`) {
		t.Errorf("list_hosts = %s, want tags to be an empty list", text)
	}
}

// The message of the database names its path, which holds the user's login.
func TestAStorageFailureDoesNotTellTheAgentWhere(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pegasus.db")
	if err := os.WriteFile(path, []byte(strings.Repeat("not a database ", 100)), 0o600); err != nil {
		t.Fatal(err)
	}
	database := sqlitedb.New(path, host.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	hosts := host.NewRepository(database)
	if _, err := hosts.ListAgentAllowed(context.Background()); err == nil || !strings.Contains(err.Error(), path) {
		t.Fatalf("ListAgentAllowed() error = %v, want one that names the path", err)
	}
	result := callListHosts(t, serve(t, Setup{Tools: []Tool{NewListHostsTool(hosts)}}).connect(t))
	if !failedInternally(t, result) {
		t.Errorf("list_hosts = %s, want only the internal error", received(t, result))
	}
}

func TestListHostsIsOfferedAsReadOnly(t *testing.T) {
	agent := serve(t, Setup{Tools: []Tool{NewListHostsTool(&FakeAgentHostLister{})}}).connect(t)
	offered, err := agent.ListTools(context.Background(), nil)
	if err != nil || len(offered.Tools) != 1 || offered.Tools[0].Name != "list_hosts" {
		t.Fatalf("ListTools() = %+v, %v; want only list_hosts", offered, err)
	}
	if !offered.Tools[0].Annotations.ReadOnlyHint {
		t.Error("list_hosts is not marked as read-only")
	}
}
