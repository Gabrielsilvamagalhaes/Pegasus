// Package chattest holds the fakes of package chat. The most important one is a
// `claude` that speaks the recorded format, so that no test spends the plan of
// anybody.
package chattest

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode"
)

const (
	switchName = "PEGASUS_FAKE_CLAUDE"
	recordName = "PEGASUS_FAKE_CLAUDE_RECORD"
	// quietName is set for a fake that says nothing of its queue.
	quietName   = "PEGASUS_FAKE_CLAUDE_QUIET"
	recordLimit = 0o600
)

// What the user can write to the fake. Any other text is answered with "You said: "
// and the text, after the block that Pegasus put before it.
const (
	// AskCommand runs `hostname` in the session "s1", which ends with exit code 1.
	AskCommand = "run a command"
	// AskSlow writes a piece of an answer and waits for a request to stop.
	AskSlow = "answer slowly"
	// AskInSteps runs `hostname` in the session "s1" until EndStep is sent, and reads then
	// all that was sent meanwhile.
	AskInSteps = "work in steps"
	EndStep    = "end the step"
	// AskDeaf is AskSlow for one that hears a signal alone.
	AskDeaf = "answer and hear nothing"
	// AskStone is AskSlow for one that must be killed.
	AskStone = "answer for ever"
	// AskLimit fails because the plan is used up.
	AskLimit = "spend the plan"
	// AskCrash ends the process in the middle.
	AskCrash = "crash"
	// AskForeign lists a tool that is not of Pegasus.
	AskForeign = "show another tool"
	// AskSkill is answered with "You used: " and the text, as a skill of the fake.
	AskSkill = "/disk-check /var"
	// AskForkedSkill runs `hostname` in a skill that runs apart.
	AskForkedSkill = "/apart"
	// AskLong has the chat summed up before the answer.
	AskLong = "long"
)

// What the fake says of its context when it is asked.
const (
	ContextUsed   = 48000
	ContextWindow = 200000
)

// Skills are those of the fake, beside a built-in command.
//
//	want := chattest.Skills
var Skills = []chat.Skill{
	{Name: "disk-check", Description: "Find what fills a disk", ArgumentHint: "[path]"},
	{Name: "apart", Description: "Work apart"},
	{Name: "superpowers:brainstorming", Plugin: "superpowers", Description: "Think first"},
}

// Main runs the tests, or the fake when this process was started as one. Call it
// from TestMain of each package that uses Programs.
//
//	func TestMain(m *testing.M) { chattest.Main(m) }
func Main(m *testing.M) {
	if os.Getenv(switchName) == "" {
		os.Exit(m.Run())
	}
	os.Exit(runClaude(os.Args[1:]))
}

// FakePrograms finds the fake `claude`, or fails with Err.
//
//	chats := chat.NewConversations(chattest.NewPrograms(t), store, t.TempDir())
type FakePrograms struct {
	Err    error
	found  claudecode.Programs
	record string
}

// NewPrograms makes the running test binary the `claude` to start.
//
//	programs := chattest.NewPrograms(t)
func NewPrograms(t *testing.T) *FakePrograms {
	t.Helper()
	path, err := os.Executable()
	if err != nil {
		t.Fatalf("find the test binary: %v", err)
	}
	record := filepath.Join(t.TempDir(), "started")
	t.Setenv(switchName, "1")
	t.Setenv(recordName, record)
	return &FakePrograms{found: claudecode.Programs{CLI: path, Relay: "/opt/pegasus/pegasus-mcp"}, record: record}
}

// Programs implements chat.ProgramFinder.
//
//	found, err := programs.Programs()
func (f *FakePrograms) Programs() (claudecode.Programs, error) { return f.found, f.Err }

// Started returns the arguments of each process that was started.
//
//	first := programs.Started(t)[0]
func (f *FakePrograms) Started(t *testing.T) [][]string {
	t.Helper()
	written, err := os.ReadFile(f.record)
	// Empty while the first process is about to write its line.
	if err != nil || len(written) == 0 {
		return nil
	}
	var started [][]string
	for _, line := range strings.Split(strings.TrimSpace(string(written)), "\n") {
		var args []string
		if err := json.Unmarshal([]byte(line), &args); err != nil {
			t.Fatalf("read the record of the fake claude: %v", err)
		}
		started = append(started, args)
	}
	return started
}

// fakeClaude is one run of the fake.
type fakeClaude struct {
	session string
	lines   chan string
	signals chan os.Signal
	queue   []queuedMessage
}

func runClaude(args []string) int {
	recordStart(args)
	claude := &fakeClaude{lines: make(chan string), signals: make(chan os.Signal, 1)}
	if problem := claude.openSession(args); problem != "" {
		_, _ = fmt.Fprintln(os.Stderr, problem)
		return 1
	}
	signal.Notify(claude.signals, syscall.SIGINT)
	go claude.readLines()
	for line := range claude.lines {
		if !claude.enqueue(line) {
			answerRequest(line)
		}
		if code := claude.answerQueue(); code != 0 {
			return code
		}
	}
	return 0
}

func recordStart(args []string) {
	record, err := os.OpenFile(os.Getenv(recordName), os.O_APPEND|os.O_CREATE|os.O_WRONLY, recordLimit)
	if err != nil {
		return
	}
	defer func() { _ = record.Close() }()
	encoded, _ := json.Marshal(args)
	_, _ = record.Write(append(encoded, '\n'))
}

// openSession keeps a file for each session in the working directory, as the real
// one keeps them by project.
func (c *fakeClaude) openSession(args []string) string {
	if slices.Contains(args, "--no-session-persistence") {
		return ""
	}
	at := slices.IndexFunc(args, func(arg string) bool { return arg == "--session-id" || arg == "--resume" })
	if at < 0 || at+1 >= len(args) {
		return "error: no session was given"
	}
	id := args[at+1]
	c.session = id + ".session"
	_, err := os.Stat(c.session)
	switch isKept := err == nil; {
	case args[at] == "--resume" && !isKept:
		return "No conversation found with session ID: " + id
	case args[at] == "--session-id" && isKept:
		return "Error: Session ID " + id + " is already in use."
	default:
		return ""
	}
}

func (c *fakeClaude) readLines() {
	defer close(c.lines)
	for scanner := bufio.NewScanner(os.Stdin); scanner.Scan(); {
		c.lines <- scanner.Text()
	}
}
