// Package roles defines the closed reusable-role vocabulary and the
// RoleHandoff v1 record that carries context, evidence, and interruption
// state between one role and the next. Roles are data only: a purpose, what
// a role consumes, and what it produces. Nothing here grants execution
// authority, launches an agent, or dispatches work; that belongs to
// runtime-specific adapters outside this package.
package roles

import "strings"

// Role is one member of the closed reusable-role vocabulary.
type Role string

// The closed role vocabulary, in canonical order. The sweeper is optional and
// may be skipped by a forward transition; every other role is mandatory. The
// verifier is terminal: the chain of a goal ends there.
const (
	RoleBuilder  Role = "builder"
	RoleSweeper  Role = "sweeper"
	RoleReviewer Role = "reviewer"
	RoleVerifier Role = "verifier"
)

// Vocabulary lists every role in canonical order.
var Vocabulary = []Role{
	RoleBuilder,
	RoleSweeper,
	RoleReviewer,
	RoleVerifier,
}

// RoleInfo is one role's data: what it is for, what it consumes, and what it
// produces. It grants no authority.
type RoleInfo struct {
	Role     Role
	Optional bool
	Purpose  string
	Consumes string
	Produces string
}

// Catalog holds RoleInfo for every role in canonical order.
var Catalog = []RoleInfo{
	{
		Role:     RoleBuilder,
		Purpose:  "Implement one unit of an accepted spec: write the code, tests, and docs for one bounded work unit.",
		Consumes: "A brief: the spec, the unit, the files to read, and its check.",
		Produces: "Committed changes with passing checks and evidence of what was built.",
	},
	{
		Role:     RoleSweeper,
		Optional: true,
		Purpose:  "Sweep the built change for loose ends: dead code, stale comments, and leftover scaffolding.",
		Consumes: "A built change and its evidence.",
		Produces: "A cleaned change with sweep findings recorded as evidence.",
	},
	{
		Role:     RoleReviewer,
		Purpose:  "Review the change for correctness, risk, and reviewability; approve or send it back for rework.",
		Consumes: "A built change, its evidence, and its acceptance criteria.",
		Produces: "A review verdict: approved for verification, or sent back to the builder with findings.",
	},
	{
		Role:     RoleVerifier,
		Purpose:  "Close the loop: check the approved change against its spec; the chain for this goal is complete.",
		Consumes: "An approved, reviewed change.",
		Produces: "A terminal verification record; no further role handoff follows in this chain.",
	},
}

// roleIndex maps each role to its position in the canonical sequence.
var roleIndex = func() map[Role]int {
	m := make(map[Role]int, len(Vocabulary))
	for i, r := range Vocabulary {
		m[r] = i
	}
	return m
}()

// optionalRole reports whether r is skippable in a forward transition.
var optionalRole = map[Role]bool{
	RoleSweeper: true,
}

// IsKnownRole reports whether r is a member of the closed vocabulary.
func IsKnownRole(r Role) bool {
	_, ok := roleIndex[r]
	return ok
}

// IsValidTransition reports whether a role handoff from from to to is
// allowed: forward to a later role in canonical order, skipping only
// optional roles strictly in between, or the single allowed backward
// transition reviewer -> builder (rework, or the next subtask of the same
// task after a clear review). The verifier is terminal: no
// transition begins from the verifier. An unknown role on either side is never
// valid.
func IsValidTransition(from, to Role) bool {
	if !IsKnownRole(from) || !IsKnownRole(to) {
		return false
	}
	if from == RoleVerifier {
		return false
	}
	if from == RoleReviewer && to == RoleBuilder {
		return true
	}
	fi, ti := roleIndex[from], roleIndex[to]
	if ti <= fi {
		return false
	}
	for i := fi + 1; i < ti; i++ {
		if !optionalRole[Vocabulary[i]] {
			return false
		}
	}
	return true
}

// PayloadExemption is the payload_kind of the record that closes the exemption of a head from review.
const PayloadExemption = "review-exemption"

// SkipsReviewer reports whether h is the one record that goes to the verifier without passing through the
// reviewer: a completed review-exemption from a role the reviewer may be skipped from (builder or sweeper:
// the roles IsValidTransition allows a handoff to the reviewer from). A head closed by an exemption was
// checked without a review that never ran. An interrupted exemption skips nothing, and every other payload kind
// still passes through the reviewer. IsValidTransition and NextRoles do not know it, and answer as before.
func SkipsReviewer(h RoleHandoff) bool {
	return h.ToRole == RoleVerifier &&
		IsValidTransition(h.FromRole, RoleReviewer) &&
		h.PayloadKind == PayloadExemption &&
		h.Status == StatusCompleted
}

// NextRoles returns, in canonical order, every role IsValidTransition allows
// as a next role from from. It returns nil when from is the verifier (terminal)
// or unknown.
func NextRoles(from Role) []Role {
	if !IsKnownRole(from) {
		return nil
	}
	var next []Role
	for _, to := range Vocabulary {
		if IsValidTransition(from, to) {
			next = append(next, to)
		}
	}
	return next
}

// EmptyChainDigest is the sentinel prev_sha256 for the first record of a
// chain: 64 ASCII zero characters. It is not a real digest; it marks "no
// previous record."
var EmptyChainDigest = strings.Repeat("0", 64)
