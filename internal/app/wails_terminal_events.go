package app

// wailsTerminalEvents sends terminal events to every window. Wails delivers
// events emitted by one goroutine in order, which terminal output relies on.
type wailsTerminalEvents struct {
	// emit is (*application.EventManager).Emit, whose data is untyped.
	emit func(name string, data ...any) bool
}

func (w wailsTerminalEvents) outputProduced(output TerminalOutput) {
	w.emit("terminal:output", output)
}

func (w wailsTerminalEvents) sessionEnded(ended TerminalEnded) {
	w.emit("terminal:ended", ended)
}
