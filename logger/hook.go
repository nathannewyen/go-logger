package logger

// Hook defines an interface for log hooks
type Hook interface {
	Levels() []Level
	Fire(entry *Entry) error
}

// LevelHooks stores hooks by level
type LevelHooks map[Level][]Hook

// Add adds a hook for specified levels
func (hooks LevelHooks) Add(hook Hook) {
	for _, level := range hook.Levels() {
		hooks[level] = append(hooks[level], hook)
	}
}

// Fire executes all hooks for the given entry level
func (hooks LevelHooks) Fire(entry *Entry) error {
	for _, hook := range hooks[entry.Level] {
		err := hook.Fire(entry)
		if err != nil {
			return err
		}
	}
	return nil
}
