package segment

// Field kinds.
const (
	KindSet   = "set"
	KindCount = "count"
)

// Field is one entry of the field registry: the only fields a rule may use,
// their operators and, for count fields, the event type they count.
type Field struct {
	Name      string   `json:"name"`
	Kind      string   `json:"kind"`
	Ops       []string `json:"ops"`
	EventType string   `json:"-"`
}

// Operators.
const (
	OpIn    = "in"
	OpNotIn = "not_in"
	OpGTE   = "gte"
	OpLTE   = "lte"
	OpEQ    = "eq"
)

// Fields is the registry (D5). Adding a field: a new entry here, its schema
// branch in schema.go, its SQL fragment in compile.go and its Turkish label in
// web/src/i18n (CLAUDE.md recipe "Yeni segment alanı").
var Fields = []Field{
	{Name: "city", Kind: KindSet, Ops: []string{OpIn, OpNotIn}},
	{Name: "language", Kind: KindSet, Ops: []string{OpIn}},
	{Name: "cart_add_count", Kind: KindCount, Ops: []string{OpGTE, OpLTE, OpEQ}, EventType: "cart_add"},
	{Name: "purchase_count", Kind: KindCount, Ops: []string{OpGTE, OpLTE, OpEQ}, EventType: "purchase"},
}

// Languages are the values of the language field (users.language).
var Languages = []string{"tr", "en"}

func fieldByName(name string) (Field, bool) {
	for _, f := range Fields {
		if f.Name == name {
			return f, true
		}
	}
	return Field{}, false
}

func countFieldNames() []any {
	var out []any
	for _, f := range Fields {
		if f.Kind == KindCount {
			out = append(out, f.Name)
		}
	}
	return out
}
