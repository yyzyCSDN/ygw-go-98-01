package alarm

type Severity int

const (
	SeverityInfo     Severity = 1
	SeverityWarning  Severity = 2
	SeverityCritical Severity = 3
)

type Event struct {
	Circuit   string
	Kind      string
	Severity  Severity
	Timestamp int64
}
