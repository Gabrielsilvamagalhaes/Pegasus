package chat

import (
	"regexp"
	"strings"
	"unicode"
)

// FailureKind is why an answer ended early. Each has a text under chat.failures in
// locales/en/chat.json.
//
//	if failure.Kind == chat.FailureSignedOut { explainHowToSignIn() }
type FailureKind string

// The reasons.
const (
	// FailureStopped: the user stopped it. That is no error.
	FailureStopped   FailureKind = "stopped"
	FailureSignedOut FailureKind = "signed_out"
	// FailureLimit: the plan or the budget of the user is used up.
	FailureLimit FailureKind = "limit_reached"
	// FailureOffline: Claude Code cannot reach the model.
	FailureOffline FailureKind = "offline"
	// FailureOverloaded: the service of the model answers with an error of its own.
	FailureOverloaded FailureKind = "overloaded"
	// FailureModel: the user cannot use the chosen model, or it does not exist.
	FailureModel FailureKind = "model_unavailable"
	// FailureNotConnected: Claude Code has no connection to Pegasus.
	FailureNotConnected FailureKind = "not_connected"
	// FailureForeignTool: Claude Code had a tool that is not of Pegasus.
	FailureForeignTool FailureKind = "foreign_tool"
	// FailureForgotten: Claude Code no longer has the chat.
	FailureForgotten FailureKind = "forgotten"
	// FailureEnded: the process ended in the middle of the answer.
	FailureEnded FailureKind = "ended"
	// FailureOther: anything else, with what Claude Code said about it.
	FailureOther FailureKind = "other"
)

// Failure is why the last answer ended early.
//
//	chat.Failure{Kind: chat.FailureLimit, Detail: "You've hit your session limit"}
type Failure struct {
	Kind FailureKind `json:"kind"`
	// Detail is what Claude Code said, for the user alone. It is neither logged nor
	// kept.
	Detail string `json:"detail"`
}

// networkWords are in what Claude Code says when it reaches nobody
// (code.claude.com/docs/en/errors, "Unable to connect to API").
var networkWords = []string{
	"unable to connect", "can't reach the api", "connection refused", "no internet route",
	"connect through your proxy", "connection dropped", "connection error", "request timed out",
}

// failureKinds are the categories of Claude Code that have a text of their own.
var failureKinds = map[string]FailureKind{
	"authentication_failed": FailureSignedOut,
	"rate_limit":            FailureLimit,
	"billing_error":         FailureLimit,
	"overloaded":            FailureOverloaded,
	"server_error":          FailureOverloaded,
	"model_not_found":       FailureModel,
}

// classifyFailure reads the category and the text of a failed request.
func classifyFailure(category, text string) *Failure {
	kind, isKnown := failureKinds[category]
	if !isKnown {
		kind = FailureOther
	}
	if (kind == FailureOther || kind == FailureOverloaded) && isAboutNetwork(text) {
		kind = FailureOffline
	}
	return &Failure{Kind: kind, Detail: readableDetail(text)}
}

func isAboutNetwork(text string) bool {
	text = strings.ToLower(text)
	for _, words := range networkWords {
		if strings.Contains(text, words) {
			return true
		}
	}
	return false
}

// classifyExit reads what the process printed on stderr before it ended.
func classifyExit(printed string) *Failure {
	if strings.Contains(printed, "No conversation found") {
		return &Failure{Kind: FailureForgotten}
	}
	return &Failure{Kind: FailureEnded, Detail: readableDetail(printed)}
}

const maxDetail = 500

// mailAddress is the account of the user, which Pegasus does not show.
var mailAddress = regexp.MustCompile(`[^\s"'<>()]+@[^\s"'<>()]+`)

// readableDetail makes a text of Claude Code short and plain.
func readableDetail(text string) string {
	text = strings.Map(plainRune, strings.ToValidUTF8(text, ""))
	text = strings.TrimSpace(mailAddress.ReplaceAllString(text, "…"))
	if letters := []rune(text); len(letters) > maxDetail {
		return string(letters[:maxDetail]) + "…"
	}
	return text
}

func plainRune(letter rune) rune {
	switch {
	case letter == '\n':
		return letter
	case unicode.IsControl(letter), unicode.Is(unicode.Cf, letter):
		return -1
	default:
		return letter
	}
}
