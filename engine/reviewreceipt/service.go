package reviewreceipt

import (
	"bytes"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// What a name is for, as an UnsafeNameError says it.
const (
	kindChange      = "change name"
	kindFeature     = "feature name"
	kindReceiptFile = "receipt file name"
)

// Service captures the review receipts of one project: it reads them from the stores the
// review tool keeps its transactions in and persists them where the project versions them,
// before the acknowledgement that burns them. It is built over the four ports and knows no
// file, process or git.
//
// A Service is built for one project, the one its ports answer for. The zero value has no
// ports and refuses to do anything.
type Service struct {
	ports Ports
}

// NewService builds the service over its ports. A missing port is not guessed around: every
// operation of the service refuses, and says which port is missing.
func NewService(p Ports) *Service {
	return &Service{ports: p}
}

// ready fails when a port is missing.
func (s *Service) ready() error {
	var missing string
	switch {
	case s == nil || s.ports.Stores == nil:
		missing = "TransactionStores"
	case s.ports.Source == nil:
		missing = "ReceiptSource"
	case s.ports.Sink == nil:
		missing = "ReceiptSink"
	case s.ports.Changes == nil:
		missing = "ChangeCatalog"
	default:
		return nil
	}
	return fmt.Errorf("reviewreceipt: the service has no %s port", missing)
}

// Capture persists every approved review receipt that survives in the project's stores into
// openspec/changes/<change>/review-receipts/, under the name its shape gives it
// (ApprovedReceipt.FileName). It returns the receipts captured (or already present
// byte-for-byte) this run, and on failure the ones that came before it.
//
// It never replaces a receipt file with different bytes: that is an error, not an overwrite.
// A lineage is persisted once per shape, however many stores hold it. The change name and
// every file name are checked to be one path component (CheckPathComponent) before the sink
// is asked anything, so a receipt is never put outside the change's folder.
func (s *Service) Capture(change string) ([]Captured, error) {
	return s.capture(InChange(change))
}

// CaptureFeature is Capture into the review-receipts folder of an ODD feature instead of a
// change's: the same receipts, kept by the same rules, for work that belongs to no SDD change.
// The feature name is checked to be one path component as a change name is.
func (s *Service) CaptureFeature(feature string) ([]Captured, error) {
	return s.capture(InFeature(feature))
}

// capture persists every surviving approved receipt into dest.
func (s *Service) capture(dest Destination) ([]Captured, error) {
	if strings.TrimSpace(dest.Name) == "" {
		return nil, fmt.Errorf("reviewreceipt: %s is required", dest.kindName())
	}
	if err := CheckPathComponent(dest.kindName(), dest.Name); err != nil {
		return nil, err
	}
	if err := s.ready(); err != nil {
		return nil, err
	}

	var captured []Captured
	err := s.eachApproved(func(sv surviving) error {
		if err := s.persist(dest, sv); err != nil {
			return err
		}
		captured = append(captured, Captured{LineageID: sv.Receipt.Lineage, Path: s.ports.Sink.Location(dest, sv.Receipt.FileName())})
		return nil
	})
	return captured, err
}

// persist keeps one receipt: nothing to do when exactly these bytes are already persisted,
// a refusal when other bytes are, and a write when none are.
func (s *Service) persist(dest Destination, sv surviving) error {
	name := sv.Receipt.FileName()
	existing, err := s.ports.Sink.Read(dest, name)
	switch {
	case err == nil:
		if bytes.Equal(existing, sv.Data) {
			return nil
		}
		return fmt.Errorf("reviewreceipt: %s already exists with different content", s.ports.Sink.Location(dest, name))
	case !errors.Is(err, ErrNotPersisted):
		return fmt.Errorf("reviewreceipt: %w", err)
	}
	if err := s.ports.Sink.Write(dest, name, sv.Data); err != nil {
		return fmt.Errorf("reviewreceipt: %w", err)
	}
	return nil
}

// eachApproved calls visit for every currently-approved receipt across the project's
// stores (either shape), once per lineage and shape, in the order the stores list them. A
// store is read when the walk gets to it, and what it holds is visited before the next is
// read, so a caller that writes as it goes has written what came before a failure. It
// stops at the first error a store or a visit returns. An approved receipt that cannot be
// kept (an *UnusableReceiptError) does not stop the walk: every other receipt is still
// visited, and the walk then fails naming each one that could not be kept, so one bad
// document never keeps the others from being persisted, and none is skipped in silence.
func (s *Service) eachApproved(visit func(surviving) error) error {
	stores, err := s.ports.Stores.Stores()
	if err != nil {
		return fmt.Errorf("reviewreceipt: %w", err)
	}
	var unusable []error
	seen := map[seenReceipt]bool{}
	for _, store := range stores {
		documents, err := s.ports.Source.Documents(store)
		if err != nil {
			return fmt.Errorf("reviewreceipt: %w", err)
		}
		for _, doc := range documents {
			r, ok := approvedIn(doc.Shape, doc.Data)
			key := seenReceipt{doc.Shape, r.Lineage}
			if !ok || seen[key] {
				continue
			}
			seen[key] = true
			// The lineage id was read from a document another program wrote; the file name
			// it makes is checked before anything is asked of the sink with it.
			if err := CheckPathComponent(kindReceiptFile, r.FileName()); err != nil {
				unusable = append(unusable, &UnusableReceiptError{Origin: doc.Origin, Err: err})
				continue
			}
			if err := visit(surviving{Receipt: r, Data: doc.Data}); err != nil {
				// The refusals collected so far are kept: a later failure drops none.
				return errors.Join(append(unusable, err)...)
			}
		}
	}
	return errors.Join(unusable...)
}

// AllSurvivingApprovedPersisted reports whether every currently-approved receipt is already
// persisted byte-for-byte in some destination of dests (the explicit capture remedy already
// ran); zero surviving receipts is true. Each destination's name is checked to be one path
// component before the sink is asked about it.
func (s *Service) AllSurvivingApprovedPersisted(dests []Destination) (bool, error) {
	if err := s.ready(); err != nil {
		return false, err
	}
	all, err := s.survivors()
	if err != nil {
		return false, err
	}
	rest, err := s.unpersisted(all, dests)
	if err != nil {
		return false, err
	}
	return len(rest) == 0, nil
}

// survivors is every currently-approved receipt, as eachApproved walks them.
func (s *Service) survivors() ([]surviving, error) {
	var all []surviving
	err := s.eachApproved(func(sv surviving) error {
		all = append(all, sv)
		return nil
	})
	return all, err
}

// unpersisted is the receipts of all that are persisted byte for byte in no destination of
// dests, in their order.
func (s *Service) unpersisted(all []surviving, dests []Destination) ([]surviving, error) {
	var rest []surviving
	for _, sv := range all {
		found := false
		for _, dest := range dests {
			if err := CheckPathComponent(dest.kindName(), dest.Name); err != nil {
				return nil, err
			}
			persisted, err := s.ports.Sink.Read(dest, sv.Receipt.FileName())
			if errors.Is(err, ErrNotPersisted) {
				continue
			}
			if err != nil {
				return nil, fmt.Errorf("reviewreceipt: %w", err)
			}
			if bytes.Equal(persisted, sv.Data) {
				found = true
				break
			}
		}
		if !found {
			rest = append(rest, sv)
		}
	}
	return rest, nil
}

// persistedAcrossChangesOrFeatures reports whether every surviving approved receipt is
// persisted byte for byte under one of changes or in any feature folder the sink keeps. The
// feature folders are listed only when a receipt is persisted under no change, so a project
// whose receipts are all under its changes never depends on them. A folder whose name capture
// would refuse is not a feature: no receipt counts as persisted in it, and it is passed over so
// that a stray folder does not stop the features beside it from counting; the folders passed over
// are answered, so a denial can name them.
func (s *Service) persistedAcrossChangesOrFeatures(changes []string) (ok bool, passedOver []string, err error) {
	all, err := s.survivors()
	if err != nil {
		return false, nil, err
	}
	dests := make([]Destination, 0, len(changes))
	for _, c := range changes {
		dests = append(dests, InChange(c))
	}
	rest, err := s.unpersisted(all, dests)
	if err != nil {
		return false, nil, err
	}
	if len(rest) == 0 {
		return true, nil, nil
	}
	features, err := s.ports.Sink.Features()
	if err != nil {
		return false, nil, fmt.Errorf("reviewreceipt: %w", err)
	}
	inFeatures := make([]Destination, 0, len(features))
	for _, f := range features {
		if CheckPathComponent(kindFeature, f) != nil {
			passedOver = append(passedOver, f)
			continue
		}
		inFeatures = append(inFeatures, InFeature(f))
	}
	if rest, err = s.unpersisted(rest, inFeatures); err != nil {
		return false, nil, err
	}
	return len(rest) == 0, passedOver, nil
}

// passedOverNote is what a denial adds about the folders persistedAcrossChangesOrFeatures passed
// over: nothing when there were none.
func passedOverNote(folders []string) string {
	if len(folders) == 0 {
		return ""
	}
	quoted := make([]string, len(folders))
	for i, f := range folders {
		quoted[i] = strconv.Quote(f)
	}
	return "; passed over folder(s) of edd/review-receipts or the legacy odd/review-receipts that capture would refuse as a feature name: " + strings.Join(quoted, ", ")
}

// DetectActiveChange returns the single non-archive change under openspec/changes/ that
// carries at least one recognized SDD artifact file (see activeChangeMarkers). It returns
// ("", nil) when there is no openspec/changes/ directory or no active change -- callers
// treat that as pass-through, not an error. More than one active change is reported as
// *MultipleActiveChangesError so callers can fail closed instead of guessing which change a
// captured receipt belongs to.
func (s *Service) DetectActiveChange() (string, error) {
	if err := s.ready(); err != nil {
		return "", err
	}
	names, err := s.ports.Changes.Changes()
	if err != nil {
		return "", fmt.Errorf("reviewreceipt: %w", err)
	}

	var active []string
	for _, name := range names {
		if name == "archive" {
			continue
		}
		for _, marker := range activeChangeMarkers() {
			held, err := s.ports.Changes.HasArtifact(name, marker)
			if err != nil {
				return "", fmt.Errorf("reviewreceipt: %w", err)
			}
			if held {
				active = append(active, name)
				break
			}
		}
	}

	switch len(active) {
	case 0:
		return "", nil
	case 1:
		return active[0], nil
	default:
		sort.Strings(active)
		return "", &MultipleActiveChangesError{Changes: active}
	}
}

// Verdict is what the service decides about a command a tool call is about to run: whether to
// deny it, and why. The zero value is an allow.
type Verdict struct {
	Deny   bool
	Reason string
}

func deny(reason string) Verdict { return Verdict{Deny: true, Reason: reason} }

// CheckCommand is the fail-closed check that runs before every shell command: only when the
// command contains acknowledgeMarker does it resolve the single active change and capture every
// surviving approved receipt before it allows the command, which burns them. How the command
// reaches it, and what the runtime is told of the verdict, is the hook adapter's.
//
// The verdict is:
//   - an allow: the command does not match, there is no openspec/changes/ directory, or
//     there is no active change to attach a receipt to.
//   - an allow: exactly one active change existed and Capture succeeded.
//   - an allow: more than one active change exists, but every surviving approved receipt is
//     already persisted byte for byte under some active change or in some feature folder the
//     sink keeps (the `capture --change <name>` or `capture --feature <name>` remedy already
//     ran) -- a fix-forward path for a retried acknowledgement. The feature folders are asked
//     for only when a receipt is under no change.
//   - a denial, with its reason: more than one active change exists and at least one surviving
//     approved receipt is unpersisted, or Capture itself failed. Fail-closed.
//
// A command that is not an acknowledgement is allowed without the service asking anything, and so
// is the empty command that a call with no command has. A service that is missing a port denies
// an acknowledgement it cannot guard.
func (s *Service) CheckCommand(command string) Verdict {
	if !strings.Contains(command, acknowledgeMarker) {
		return Verdict{}
	}
	if err := s.ready(); err != nil {
		return deny(fmt.Sprintf("review-receipt: %v", err))
	}

	change, err := s.DetectActiveChange()
	if err != nil {
		var multi *MultipleActiveChangesError
		if errors.As(err, &multi) {
			allPersisted, passedOver, perr := s.persistedAcrossChangesOrFeatures(multi.Changes)
			if perr != nil {
				return deny(fmt.Sprintf("review-receipt: %v", perr))
			}
			if allPersisted {
				return Verdict{}
			}
			return deny(multi.Error() + passedOverNote(passedOver))
		}
		return deny(fmt.Sprintf("review-receipt: %v", err))
	}
	if change == "" {
		return Verdict{}
	}

	if _, err := s.Capture(change); err != nil {
		return deny(fmt.Sprintf("review-receipt: capture failed: %v", err))
	}
	return Verdict{}
}
