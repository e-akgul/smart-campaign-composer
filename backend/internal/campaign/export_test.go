package campaign

// SetHook makes the expansion ("expand") and the start of a plan ("start")
// call f with the campaign id once it is picked; nil removes it.
func SetHook(f func(stage, id string)) {
	if f == nil {
		testHook.Store(nil)
		return
	}
	testHook.Store(&f)
}
