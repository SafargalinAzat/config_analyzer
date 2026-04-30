package rules

var registry []Rule

func Register(r Rule) {
	registry = append(registry, r)
}

func All() []Rule {
	return registry
}

func init() {
	Register(&DebugLogRule{})
	Register(&PlainPasswordRule{})
	Register(&WildcardBindRule{})
	Register(&TLSDisabledRule{})
	Register(&WeakAlgoRule{})
}
