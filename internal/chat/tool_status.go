package chat

// statusCompleted is the status of a command that ended, with its exit code.
const statusCompleted = "completed"

// statusRulesChanged is the status of a call that was refused with the AGENTS.md of the
// host, which the agent did not have yet.
const statusRulesChanged = "rules_changed"

// itemStates are the statuses that the tools of internal/mcp answer with. They are
// words of a protocol between two programs, so they are repeated here and the two
// packages do not know each other.
var itemStates = map[string]ItemState{
	statusCompleted:                StateDone,
	"running":                      StateStillRunning,
	"running_or_waiting_for_input": StateStillRunning,
	"answering_sudo":               StateStillRunning,
	"denied":                       StateDenied,
	"approval_timed_out":           StateUnanswered,
	"user_in_control":              StateTakenOver,
	"handed_back":                  StateTakenOver,
	"sudo_password_misdirected":    StateUnfinished,
	"outcome_unknown":              StateUnfinished,
	"rules_unreadable":             StateFailed,
}

// stateOf reads how a call ended. A look at the terminal is done whatever it saw
// there: its status is the one of the command.
func stateOf(answer ToolAnswer, kind ItemKind) ItemState {
	if answer.IsError {
		return StateFailed
	}
	state, isKnown := itemStates[answer.Status]
	switch {
	case kind == KindCommand && answer.Status == "" && answer.ExitCode != nil:
		return StateDone
	case kind == KindCommand && !isKnown:
		return StateUnfinished
	case kind != KindCommand && (!isKnown || state == StateStillRunning || state == StateUnfinished):
		return StateDone
	default:
		return state
	}
}
