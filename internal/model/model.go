// Package model defines the core data types shared by the engine, the CLI and
// the MCP layer. These types are contracts: they are serialized into plans and
// JSON output, so a change that is not additive needs a new schema version.
package model

import "time"

// SchemaVersion is the version of every JSON document macdoc emits.
const SchemaVersion = "3"

// Risk is the safety class of an opportunity (docs/safety/safety-model.md §2).
type Risk string

// The risk classes of an opportunity (docs/safety/safety-model.md §2).
const (
	RiskSafe    Risk = "SAFE"
	RiskCaution Risk = "CAUTION"
	RiskRisky   Risk = "RISKY"
	RiskAdvise  Risk = "ADVISE"
	RiskBlocked Risk = "BLOCKED"
)

// Source says where a number came from. Unknown is never shown as zero.
type Source string

// Where a number came from, strongest first.
const (
	SourceMeasured  Source = "measured"
	SourceTool      Source = "tool"
	SourceEstimated Source = "estimated"
	SourceUnknown   Source = "unknown"
)

// Bytes is a size together with its provenance.
type Bytes struct {
	Value  int64  `json:"value"`
	Source Source `json:"source"`
	Reason string `json:"reason,omitempty"` // why it is unknown or estimated
}

// Method is how an opportunity would be reclaimed.
type Method string

// How an opportunity is reclaimed.
const (
	MethodNative     Method = "native"
	MethodQuarantine Method = "quarantine"
	MethodAdvise     Method = "advise"
	// MethodSweep removes every file named exactly .DS_Store below a folder
	// (ADR 0014 §4); nothing else is touched and nothing is quarantined.
	MethodSweep Method = "sweep"
	// MethodSystem removes one item of a named system location with
	// administrator rights (ADR 0014 §1): permanent, never quarantined.
	MethodSystem Method = "system"
)

// RestoreKind describes what it costs to get reclaimed data back.
type RestoreKind string

// What it costs to get an item back after it is removed.
const (
	RestoreRebuild       RestoreKind = "rebuild"
	RestoreRedownload    RestoreKind = "redownload"
	RestoreIrreplaceable RestoreKind = "irreplaceable"
	RestoreNone          RestoreKind = "none"
)

// Restore is the cost of undoing a cleanup by regenerating the data.
type Restore struct {
	Kind            RestoreKind `json:"kind"`
	Note            string      `json:"note,omitempty"`
	RedownloadBytes int64       `json:"redownload_bytes,omitempty"`
}

// Opportunity is one reclaimable item found by a scan and matched to a recipe.
type Opportunity struct {
	ID         string   `json:"id"` // "O-xxxxxx", opaque and stable per scan
	ScanID     string   `json:"scan_id"`
	RecipeID   string   `json:"recipe_id"`
	Title      string   `json:"title"`
	Target     string   `json:"target"` // canonical path; display only outside the engine
	Bytes      Bytes    `json:"bytes"`
	Risk       Risk     `json:"risk"`
	Method     Method   `json:"method"`
	IdleDays   int      `json:"idle_days"` // -1 if unknown
	Restore    Restore  `json:"restore"`
	Confidence float64  `json:"confidence"` // 0..1
	Explain    string   `json:"explain"`
	Steps      []string `json:"steps,omitempty"` // what the user can do by hand

	Category  string   `json:"category"`
	Toolchain string   `json:"toolchain"`
	Command   []string `json:"command,omitempty"` // native method: exact argv, {id} already substituted
	DryRun    []string `json:"dry_run,omitempty"` // the tool's own dry-run argv, if any
	Note      string   `json:"note,omitempty"`    // instance-specific detail from the detector
	// RiskReason says why Risk is above the recipe's base risk, e.g. "it
	// changed in the last 7 days" or "the project has uncommitted changes".
	RiskReason string `json:"risk_reason,omitempty"`
}

// Origin records who created a plan.
type Origin string

// Who created a plan.
const (
	OriginCLI    Origin = "cli"
	OriginClaude Origin = "claude"
	// OriginMCP is a plan Claude made over MCP while MCP cleanup is on
	// (ADR 0025). It runs only with the approval of macdoc's dialog.
	OriginMCP Origin = "mcp"
)

// Assistant reports whether an assistant, not a person, made the plan. The
// planner refuses system and sweep items in such a plan.
func (o Origin) Assistant() bool { return o == OriginClaude || o == OriginMCP }

// Fingerprint identifies a filesystem target at plan time so the executor can
// detect changes before acting (docs/safety/safety-model.md §4.3).
type Fingerprint struct {
	Dev        uint64 `json:"dev"`
	Ino        uint64 `json:"ino"`
	MtimeNS    int64  `json:"mtime_ns"`
	AllocBytes int64  `json:"alloc_bytes"`
}

// PlanItem is one action in a sealed plan.
type PlanItem struct {
	OpportunityID string   `json:"opportunity_id"`
	RecipeID      string   `json:"recipe_id"`
	Title         string   `json:"title"`
	Target        string   `json:"target"` // quarantine: the folder to move; native: informational ("" if none)
	ExpectedBytes int64    `json:"expected_bytes"`
	BytesSource   Source   `json:"bytes_source"` // unknown: Expected is 0 and must not be shown as 0
	Risk          Risk     `json:"risk"`
	RiskReason    string   `json:"risk_reason,omitempty"`
	Method        Method   `json:"method"`
	Argv          []string `json:"argv,omitempty"` // native method only
	// Privileged means the command runs with administrator rights, after the
	// person types the Mac password at the system prompt (ADR 0014).
	Privileged    bool        `json:"privileged,omitempty"`
	Preconditions []string    `json:"preconditions,omitempty"`
	Restore       Restore     `json:"restore"`
	Fingerprint   Fingerprint `json:"fingerprint"` // quarantine only; zero for native
}

// Plan is an immutable, hash-sealed dry-run plan.
type Plan struct {
	SchemaVersion string     `json:"schema_version"`
	ID            string     `json:"id"` // "P-XXXX"
	CreatedAt     time.Time  `json:"created_at"`
	ExpiresAt     time.Time  `json:"expires_at"`
	Origin        Origin     `json:"origin"`
	ScanID        string     `json:"scan_id"`
	Request       string     `json:"request"` // how it was asked for, e.g. "--safe" or "O-ab12cd O-k3m9pq"
	Items         []PlanItem `json:"items"`
	TotalBytes    int64      `json:"total_bytes"`      // known expected bytes only
	SHA256        string     `json:"sha256,omitempty"` // excluded from the hashed content
}

// Envelope wraps every --json output (docs/product/cli-ux.md §3).
type Envelope struct {
	SchemaVersion string    `json:"schema_version"`
	Command       string    `json:"command"`
	GeneratedAt   time.Time `json:"generated_at"`
	Data          any       `json:"data"`
	Warnings      []string  `json:"warnings,omitempty"`
}
