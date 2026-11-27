package roles

import "testing"

func TestVocabularyCanonicalOrder(t *testing.T) {
	want := []Role{
		RoleBuilder,
		RoleSweeper,
		RoleReviewer,
		RoleVerifier,
	}
	if len(Vocabulary) != len(want) {
		t.Fatalf("Vocabulary length = %d, want %d", len(Vocabulary), len(want))
	}
	for i, r := range want {
		if Vocabulary[i] != r {
			t.Fatalf("Vocabulary[%d] = %q, want %q", i, Vocabulary[i], r)
		}
	}
}

func TestCatalogCoversEveryRoleWithData(t *testing.T) {
	if len(Catalog) != len(Vocabulary) {
		t.Fatalf("Catalog length = %d, want %d", len(Catalog), len(Vocabulary))
	}
	seen := make(map[Role]bool, len(Catalog))
	for _, info := range Catalog {
		if info.Purpose == "" {
			t.Fatalf("role %q has blank Purpose", info.Role)
		}
		if info.Consumes == "" {
			t.Fatalf("role %q has blank Consumes", info.Role)
		}
		if info.Produces == "" {
			t.Fatalf("role %q has blank Produces", info.Role)
		}
		seen[info.Role] = true
	}
	for _, r := range Vocabulary {
		if !seen[r] {
			t.Fatalf("Catalog is missing role %q", r)
		}
	}
}

func TestIsKnownRole(t *testing.T) {
	tests := []struct {
		name string
		role Role
		want bool
	}{
		{"builder known", RoleBuilder, true},
		{"verifier known", RoleVerifier, true},
		{"unknown role rejected", Role("astronaut"), false},
		{"empty role rejected", Role(""), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsKnownRole(tt.role); got != tt.want {
				t.Fatalf("IsKnownRole(%q) = %v, want %v", tt.role, got, tt.want)
			}
		})
	}
}

func TestIsValidTransition(t *testing.T) {
	tests := []struct {
		name string
		from Role
		to   Role
		want bool
	}{
		{"builder to sweeper", RoleBuilder, RoleSweeper, true},
		{"builder skips the sweeper to reviewer", RoleBuilder, RoleReviewer, true},
		{"sweeper to reviewer", RoleSweeper, RoleReviewer, true},
		{"reviewer to verifier", RoleReviewer, RoleVerifier, true},
		{"reviewer back to builder is the only backward transition", RoleReviewer, RoleBuilder, true},
		{"sweeper back to builder is refused", RoleSweeper, RoleBuilder, false},
		{"reviewer back to sweeper is refused", RoleReviewer, RoleSweeper, false},
		{"builder cannot skip the reviewer to verifier", RoleBuilder, RoleVerifier, false},
		{"sweeper cannot skip the reviewer to verifier", RoleSweeper, RoleVerifier, false},
		{"verifier is terminal: nothing follows it", RoleVerifier, RoleReviewer, false},
		{"verifier cannot restart the chain", RoleVerifier, RoleBuilder, false},
		{"self transition is refused", RoleBuilder, RoleBuilder, false},
		{"unknown from role refused", Role("astronaut"), RoleBuilder, false},
		{"unknown to role refused", RoleBuilder, Role("astronaut"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidTransition(tt.from, tt.to); got != tt.want {
				t.Fatalf("IsValidTransition(%q, %q) = %v, want %v", tt.from, tt.to, got, tt.want)
			}
		})
	}
}

func TestNextRoles(t *testing.T) {
	tests := []struct {
		name string
		from Role
		want []Role
	}{
		{"builder allows sweeper or reviewer", RoleBuilder, []Role{RoleSweeper, RoleReviewer}},
		{"sweeper allows reviewer", RoleSweeper, []Role{RoleReviewer}},
		{"reviewer allows verifier or rework to builder", RoleReviewer, []Role{RoleBuilder, RoleVerifier}},
		{"verifier is terminal", RoleVerifier, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NextRoles(tt.from)
			if len(got) != len(tt.want) {
				t.Fatalf("NextRoles(%q) = %v, want %v", tt.from, got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("NextRoles(%q) = %v, want %v", tt.from, got, tt.want)
				}
			}
		})
	}
}

func TestEmptyChainDigestIsSixtyFourZeros(t *testing.T) {
	if len(EmptyChainDigest) != 64 {
		t.Fatalf("EmptyChainDigest length = %d, want 64", len(EmptyChainDigest))
	}
	for _, c := range EmptyChainDigest {
		if c != '0' {
			t.Fatalf("EmptyChainDigest = %q, want all zeros", EmptyChainDigest)
		}
	}
}
