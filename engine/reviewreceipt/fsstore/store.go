// Package fsstore is the file-backed adapter of the review receipt capture: what
// engine/reviewreceipt asks of the world through its ports (ports.go there), answered from
// git and files.
//
// One Store, built over a project root, is the four ports of the domain at once:
//
//   - TransactionStores: the review-transaction stores of the repository the project root is
//     in, <git dir>/gentle-ai/review-transactions/v2 for the working tree's own git
//     directory and for the one every working tree of the repository shares (the same
//     directory in a plain repository, two in a linked working tree, where an active review
//     lives under the working tree's own).
//   - ReceiptSource: the documents of those stores, one directory per lineage holding the
//     legacy review-receipt.json and the lifecycle review-state.json.
//   - ReceiptSink: openspec/changes/<change>/review-receipts/ for a change, and
//     edd/review-receipts/<feature>/ for a feature (read from the legacy
//     odd/review-receipts/<feature>/ too), under the openspec root, where the project versions
//     what it captured; and the FeatureCatalog it embeds, the directories under both folders.
//   - ChangeCatalog: the directories under <openspec root>/openspec/changes.
//
// The project root is where git is asked to start: it may be the working tree's toplevel or
// any directory inside it. The hook's working directory is whatever the runner gives it
// ($CLAUDE_PROJECT_DIR, or the shell's), and it is not always the toplevel, so git is asked
// which working tree holds the directory (gitprov's Locate, which finds the toplevel from a
// subdirectory and judges it as strictly as the rest of the engine does) and the stores are
// found from there. openspec/ is found from that toplevel too: a session started in a
// subdirectory of the project captures into the project's change, instead of passing the
// acknowledgement through and losing the receipt. Two cases keep the directory as it was
// given: when it is the toplevel itself, so the paths printed keep the form they always had,
// and when the toplevel has no openspec/changes (or git cannot say where it is) but the
// directory has its own, which is served as it always was, because it is the only place the
// receipt can go. A toplevel whose openspec/changes cannot be looked at for another reason than
// that it is absent (no permission, an I/O error) is not the second case: the change may be there,
// so the ports that can say so return the error, and the hook, which is fail-closed, denies. One
// question is asked of git for this, the first time a port needs it.
//
// Git is reached only through the Locator the composition root hands in, which is gitprov in
// production; the package starts no process. Files are written with engine/atomicfile.
//
// The layout and the on-disk bytes are a contract with every earlier version of the program
// and with the tool that writes the transactions, and they do not change here: a receipt is
// persisted byte for byte, mode 0600, in a folder of mode 0755 (subject to the umask), under
// <lineage>.json or <lineage>.review-state.json. The words of a failure are the ones the
// domain's package printed before the move, except that a failure to write now carries
// engine/atomicfile's words ("atomicfile: create temporary file: ..."), a git failure
// carries the words of the git question gitprov asks first, and a store is named by the
// path gitprov resolved (symlinks followed). A repository that gitprov refuses (no working
// tree, a forged gitfile, GIT_DIR in the environment) is refused here as everywhere else;
// one with no commit yet is served.
package fsstore

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/atomicfile"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/gitprov"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/reviewreceipt"
)

// storeRelPath is the transaction store location relative to a git directory.
const storeRelPath = "gentle-ai/review-transactions/v2"

// The two files a lineage directory of a store holds, one per shape.
const (
	receiptFileName = "review-receipt.json"
	stateFileName   = "review-state.json"
)

// receiptsFolder is the folder of a change that holds the persisted receipts.
const receiptsFolder = "review-receipts"

// tempPattern names the temporary files of a write of either shape of document the package
// persists (a lineage's legacy receipt, <lineage>.json, or its lifecycle state,
// <lineage>.review-state.json): hidden, and the name tells a person that a leftover is a
// review receipt that was being put in place, not which of the two it was.
const tempPattern = ".review-receipt-*.json.tmp"

// Locator finds the git working tree that holds a directory. gitprov.Observer is the
// production one.
type Locator interface {
	Locate(dir string) (gitprov.Observation, error)
}

var _ Locator = gitprov.Observer{}

// Store is the four ports of the review receipt capture over one project root.
type Store struct {
	root string
	git  Locator
	// place is where openspec/ is found, decided once and shared by every copy of the value.
	place *placement
}

// placement is the directory openspec/ is looked for under, found the first time it is needed, or
// the reason it could not be found.
type placement struct {
	once sync.Once
	dir  string
	err  error
}

// New builds the store over the project root, which is where openspec/ is looked for and
// where git is asked to start (see the package comment), and the locator git is asked
// through. Nothing is read until the store is used.
func New(root string, git Locator) (Store, error) {
	if root == "" {
		return Store{}, errors.New("review receipt store: the project root is required")
	}
	if git == nil {
		return Store{}, errors.New("review receipt store: a git locator is required")
	}
	return Store{root: root, git: git, place: &placement{}}, nil
}

// openspecRoot is the directory openspec/ is looked for under: the toplevel of the working tree
// that holds the root, when that is another directory than the root and has openspec/changes,
// and the root as it was given otherwise (see the package comment). It is an error when the
// toplevel's openspec/changes cannot be looked at for a reason other than its absence: the
// receipts could be there, so the directory below is not served in its place.
//
// A Store that was not built by New (the zero value) has no placement to share, and decides on
// every use.
func (s Store) openspecRoot() (string, error) {
	if s.place == nil {
		return s.locateOpenspecRoot()
	}
	s.place.once.Do(func() { s.place.dir, s.place.err = s.locateOpenspecRoot() })
	return s.place.dir, s.place.err
}

func (s Store) locateOpenspecRoot() (string, error) {
	abs, err := filepath.Abs(s.root)
	if err != nil || s.git == nil {
		return s.root, nil
	}
	obs, err := s.git.Locate(abs)
	if err != nil || obs.Toplevel == "" {
		return s.root, nil
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil && resolved == obs.Toplevel {
		return s.root, nil
	}
	changes := filepath.Join(obs.Toplevel, "openspec", "changes")
	info, err := os.Stat(changes)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return s.root, nil
	case err != nil:
		return "", fmt.Errorf("stat %s: %w", changes, unwrapPathError(err))
	case !info.IsDir():
		return s.root, nil
	}
	return obs.Toplevel, nil
}

// unwrapPathError is the error of the file system behind the path an *fs.PathError names, for a
// message that names the path itself.
func unwrapPathError(err error) error {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return pathErr.Err
	}
	return err
}

// Stores is reviewreceipt.TransactionStores.
func (s Store) Stores() ([]reviewreceipt.Store, error) {
	abs, err := filepath.Abs(s.root)
	if err != nil {
		return nil, err
	}
	obs, err := s.git.Locate(abs)
	if err != nil {
		return nil, err
	}
	rel := filepath.FromSlash(storeRelPath)
	stores := []reviewreceipt.Store{reviewreceipt.Store(filepath.Join(obs.GitDir, rel))}
	if obs.CommonDir != obs.GitDir {
		stores = append(stores, reviewreceipt.Store(filepath.Join(obs.CommonDir, rel)))
	}
	return stores, nil
}

// Documents is reviewreceipt.ReceiptSource. A store that does not exist holds nothing, and a
// document that does not exist is absent: the stores belong to another tool, which may leave
// a lineage half written. A store or a document that is there and cannot be read is an error
// that names it, never an absence, because the hook counts the approved receipts it reads:
// one dropped in silence would let an acknowledgement proceed and lose that receipt.
func (s Store) Documents(store reviewreceipt.Store) ([]reviewreceipt.Document, error) {
	dir := string(store)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}
	var documents []reviewreceipt.Document
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		for _, file := range []struct {
			shape reviewreceipt.Shape
			name  string
		}{{reviewreceipt.ShapeReceipt, receiptFileName}, {reviewreceipt.ShapeState, stateFileName}} {
			path := filepath.Join(dir, e.Name(), file.name)
			data, err := os.ReadFile(path)
			if err != nil {
				if os.IsNotExist(err) {
					continue
				}
				// The path is named once: the cause of a *fs.PathError, not its own text.
				return nil, fmt.Errorf("read %s: %w", path, unwrapPathError(err))
			}
			documents = append(documents, reviewreceipt.Document{Shape: file.shape, Data: data, Origin: path})
		}
	}
	return documents, nil
}

// folderUnder is the review-receipts folder of the destination under root: a change's is
// openspec/changes/<change>/review-receipts, a feature's is edd/review-receipts/<feature>,
// beside the feature's work docs/playbook/works/<feature>/. A destination of no kind the
// domain names is refused.
func folderUnder(root string, dest reviewreceipt.Destination) (string, error) {
	switch dest.Kind {
	case reviewreceipt.DestinationChange:
		return filepath.Join(root, "openspec", "changes", dest.Name, receiptsFolder), nil
	case reviewreceipt.DestinationFeature:
		return filepath.Join(root, featuresFolder, dest.Name), nil
	}
	return "", fmt.Errorf("review receipt store: a destination of unknown kind %d", dest.Kind)
}

// featuresFolder is the folder, under the openspec root, that holds one review-receipts folder
// per feature, and the one every write of a feature goes to.
var featuresFolder = filepath.Join("edd", "review-receipts")

// legacyFeaturesFolder is where the receipts of a feature were kept before featuresFolder
// (edd-rename-2). Repositories where trysm was installed before the rename still hold it, so its
// features are listed and its receipts read, and nothing is written to it.
var legacyFeaturesFolder = filepath.Join("odd", "review-receipts")

// folder is the review-receipts folder of a destination, under the openspec root.
func (s Store) folder(dest reviewreceipt.Destination) (string, error) {
	root, err := s.openspecRoot()
	if err != nil {
		return "", err
	}
	return folderUnder(root, dest)
}

// Location is reviewreceipt.ReceiptSink.Location. It only says where a receipt is, for a person to
// read: when the toplevel's openspec cannot be looked at it says the directory the store was
// given, and nothing is read from or written to it (Read and Write refuse).
//
// For a feature it names the file Read reads or reports: the one of the legacy
// odd/review-receipts when edd/review-receipts has none of that name and the legacy path is not
// absent (it is there, or it cannot be looked at, which Read refuses naming it), edd's otherwise. A
// link is followed, as Read follows it.
func (s Store) Location(dest reviewreceipt.Destination, name string) string {
	folder, err := s.folder(dest)
	if err != nil {
		if folder, err = folderUnder(s.root, dest); err != nil {
			folder = s.root
		}
		return filepath.Join(folder, name)
	}
	path := filepath.Join(folder, name)
	legacy, ok := s.legacyPath(dest, name)
	if !ok {
		return path
	}
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		if _, err := os.Stat(legacy); !errors.Is(err, fs.ErrNotExist) {
			return legacy
		}
	}
	return path
}

// legacyPath is the path of the receipt called name of a feature in the legacy
// odd/review-receipts, under the openspec root; ok is false for a destination that is not a
// feature, or when the openspec root cannot be found (s.folder has then refused already).
func (s Store) legacyPath(dest reviewreceipt.Destination, name string) (string, bool) {
	if dest.Kind != reviewreceipt.DestinationFeature {
		return "", false
	}
	root, err := s.openspecRoot()
	if err != nil {
		return "", false
	}
	return filepath.Join(root, legacyFeaturesFolder, dest.Name, name), true
}

// Features is reviewreceipt.FeatureCatalog: the directories under edd/review-receipts and the
// legacy odd/review-receipts of the openspec root, sorted, each once. Only a directory is a
// feature, so a stray file or a link is not one. A project without either folder has none; one
// that is there and cannot be read is an error that names it.
func (s Store) Features() ([]string, error) {
	root, err := s.openspecRoot()
	if err != nil {
		return nil, err
	}
	var names []string
	for _, folder := range []string{featuresFolder, legacyFeaturesFolder} {
		dir := filepath.Join(root, folder)
		entries, err := os.ReadDir(dir)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("read %s: %w", dir, unwrapPathError(err))
		}
		for _, e := range entries {
			if e.IsDir() {
				names = append(names, e.Name())
			}
		}
	}
	slices.Sort(names)
	return slices.Compact(names), nil
}

// notPersisted is the error for a receipt with no file. Its text is the file system's own
// behind the path, and it is reviewreceipt.ErrNotPersisted as well as fs.ErrNotExist.
type notPersisted struct {
	path string
	err  error
}

func (e notPersisted) Error() string   { return fmt.Sprintf("read %s: %v", e.path, e.err) }
func (e notPersisted) Unwrap() []error { return []error{reviewreceipt.ErrNotPersisted, e.err} }

// Read is reviewreceipt.ReceiptSink.Read. A receipt of a feature is read from
// edd/review-receipts and from the legacy odd/review-receipts, where a capture before the rename
// put it (edd-rename-2): a name one folder holds is read from it, a name both hold is read when the
// two files hold the same bytes and refused naming both otherwise, so a receipt of one folder never
// silently stands for a different one of the other. A legacy path that cannot be read, for anything
// but its absence, is an error even when edd holds the receipt: the store cannot tell whether it
// holds a different one, so it fails closed, as the results store does. The refusal of a receipt in
// neither names the path of edd, where a capture would write it.
func (s Store) Read(dest reviewreceipt.Destination, name string) ([]byte, error) {
	folder, err := s.folder(dest)
	if err != nil {
		return nil, err
	}
	path := filepath.Join(folder, name)
	data, err := readReceipt(path)
	legacyPath, ok := s.legacyPath(dest, name)
	if !ok || (err != nil && !errors.Is(err, reviewreceipt.ErrNotPersisted)) {
		return data, err
	}
	legacy, legacyErr := readReceipt(legacyPath)
	switch {
	case errors.Is(legacyErr, reviewreceipt.ErrNotPersisted):
		return data, err
	case legacyErr != nil:
		return nil, legacyErr
	case err != nil:
		return legacy, nil
	case !bytes.Equal(data, legacy):
		return nil, fmt.Errorf("review receipt store: %s and %s hold different bytes; remove one", path, legacyPath)
	}
	return data, nil
}

// readReceipt is the bytes of the file at path, notPersisted when there is none.
func readReceipt(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, notPersisted{path, err}
		}
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return data, nil
}

// Write is reviewreceipt.ReceiptSink.Write: a temporary file in the folder, flushed, then
// put in place by rename, so a reader sees all of the receipt or none and a failure leaves
// no file behind.
func (s Store) Write(dest reviewreceipt.Destination, name string, data []byte) error {
	folder, err := s.folder(dest)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", folder, err)
	}
	return atomicfile.WriteFile(filepath.Join(folder, name), data, atomicfile.Options{Perm: 0o600, Sync: true, TempPattern: tempPattern})
}

// Changes is reviewreceipt.ChangeCatalog. Only a directory is a change, so a stray file or a
// link is not one.
func (s Store) Changes() ([]string, error) {
	root, err := s.openspecRoot()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(root, "openspec", "changes")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

// HasArtifact is reviewreceipt.ChangeCatalog.HasArtifact: whether the change holds a file or
// a directory by that name, followed through a link as a person looking at the folder would.
// Only the absence of the name is "no": any other answer of the file system (no permission to look
// inside the change, an I/O error) is an error that names the path, as it is for the other ports.
func (s Store) HasArtifact(change, name string) (bool, error) {
	root, err := s.openspecRoot()
	if err != nil {
		return false, err
	}
	path := filepath.Join(root, "openspec", "changes", change, name)
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("stat %s: %w", path, unwrapPathError(err))
	}
	return true, nil
}
