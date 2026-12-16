// This file ports upstream apps/p4/src/base-code.ts: recording p4's three base
// code units (web page bundle, server bootstrap, and session worker entry) on
// the first apply or Record() call, with per-base deadlines, single-flight
// retries for failed scans, edited-since detection, and INSTALLED_BASES for
// release builds.
package p4core

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	nodesurfaces "github.com/Pi-in-Go/PiG/chord/nextnode/surfaces"
	"github.com/Pi-in-Go/piggy/internal/base"
)

// BaseRecordMS is the default deadline in milliseconds for recording one base
// (upstream BASE_RECORD_MS = 180_000).
const BaseRecordMS = 180_000

// BaseRecordTimeout is the default deadline duration for recording one base.
const BaseRecordTimeout = BaseRecordMS * time.Millisecond

// NotBuiltHash is the sentinel hash recorded for a page base whose build failed
// (upstream NOT_BUILT): no file bytes have this hash, so it stays changed
// until a restart.
const NotBuiltHash = "not built at the start"

// SurfaceBuilt is the outcome of building the web page's base bundle.
type SurfaceBuilt struct {
	Kind   string            // "built" | "failed"
	Base   string            // bundle hash when Kind == "built"
	Inputs map[string]string // file path -> bytes SHA-256 hash
	Error  error             // failure reason when Kind == "failed"
}

// BaseWatcher is the subset of Plugins needed by BaseRecords.
type BaseWatcher interface {
	WatchBase(ctx context.Context, inputs map[string]string) error
}

// NodeBaseScanner scans the static module graph of a Node entry file.
type NodeBaseScanner func(ctx context.Context, entry string, conditions []string) (map[string]string, error)

// DeadlineFactory creates a context bounded by d (overridable in tests to drive
// deadlines deterministically).
type DeadlineFactory func(parent context.Context, d time.Duration) (context.Context, context.CancelFunc)

// BaseRecordsOptions configures BaseRecords (upstream BaseRecordsOptions).
type BaseRecordsOptions struct {
	Plugins        BaseWatcher
	PageEntry      string
	PageBuild      func(ctx context.Context) SurfaceBuilt
	Bootstrap      string
	Worker         WorkerLaunchSpec
	LoadedAt       base.EpochMs
	Report         func(b base.ServerBase, err error)
	Deadline       time.Duration   // defaults to BaseRecordTimeout
	NewDeadline    DeadlineFactory // defaults to context.WithTimeout
	ScanNode       NodeBaseScanner // defaults to ScanNodeBaseInputs
	ServerExecArgv []string
	NodeOptions    string
}

// Bases is what an apply asks of the base records (upstream Bases).
type Bases interface {
	Compared(ctx context.Context) (base.BaseComparison, error)
	PageLate() (string, bool)
	Record()
}

type installedBases struct{}

func (installedBases) Compared(context.Context) (base.BaseComparison, error) {
	return base.BaseComparison{Kind: "compared"}, nil
}

func (installedBases) PageLate() (string, bool) { return "", false }
func (installedBases) Record()                  {}

// InstalledBases is the Bases implementation for an installed release
// (upstream INSTALLED_BASES): records nothing and always answers compared.
var InstalledBases Bases = installedBases{}

type scanKind int

const (
	scanScanning scanKind = iota
	scanRecorded
	scanFailed
)

type scanState struct {
	kind scanKind
	done chan struct{}
	err  string
}

type pageBuildKind int

const (
	pageBuilding pageBuildKind = iota
	pageLateState
	pageEnded
)

type pageBuildState struct {
	kind pageBuildKind
	why  string
}

// BaseRecords lazily records a source checkout's three bases (web, server,
// worker) at the first apply or Record() call (upstream BaseRecords).
type BaseRecords struct {
	opts      BaseRecordsOptions
	own       context.Context
	deadline  time.Duration
	mkTimeout DeadlineFactory
	scanNode  NodeBaseScanner

	mu        sync.Mutex
	pageDone  chan struct{}
	pageErr   error
	pageBuild pageBuildState
	scans     map[base.ServerBase]*scanState
}

// NewBaseRecords creates a BaseRecords bound to own (cancelled on server close).
func NewBaseRecords(opts BaseRecordsOptions, own context.Context) *BaseRecords {
	if own == nil {
		own = context.Background()
	}
	d := opts.Deadline
	if d <= 0 {
		d = BaseRecordTimeout
	}
	mk := opts.NewDeadline
	if mk == nil {
		mk = context.WithTimeout
	}
	scanner := opts.ScanNode
	if scanner == nil {
		scanner = ScanNodeBaseInputs
	}
	return &BaseRecords{
		opts:      opts,
		own:       own,
		deadline:  d,
		mkTimeout: mk,
		scanNode:  scanner,
		pageBuild: pageBuildState{kind: pageBuilding},
		scans:     make(map[base.ServerBase]*scanState),
	}
}

// Compared waits until every base is recorded or past its deadline, bounded by
// ctx and the server's own context. A caller already cancelled starts nothing.
// Any previously failed scan is retried once across concurrent callers.
func (b *BaseRecords) Compared(ctx context.Context) (base.BaseComparison, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	// A caller already gone (or a closed server) starts nothing.
	if err := firstCanceledErr(b.own, ctx); err != nil {
		return base.BaseComparison{}, err
	}

	b.mu.Lock()
	pageCh := b.pageDone
	if pageCh == nil {
		pageCh = b.startLocked()
	}
	b.mu.Unlock()

	if err := waitChannelBounded(pageCh, b.own, ctx); err != nil {
		return base.BaseComparison{}, err
	}
	b.mu.Lock()
	pErr := b.pageErr
	b.mu.Unlock()
	if pErr != nil {
		return base.BaseComparison{}, pErr
	}

	// Retry any failed scans once before waiting.
	b.mu.Lock()
	for _, sb := range []base.ServerBase{base.BaseServer, base.BaseWorker} {
		if st, ok := b.scans[sb]; ok && st.kind == scanFailed {
			b.startScanLocked(sb, pageCh)
		}
	}
	b.mu.Unlock()

	failed := make([]base.BaseComparisonFailure, 0, 3)

	b.mu.Lock()
	if b.pageBuild.kind == pageLateState {
		failed = append(failed, base.BaseComparisonFailure{
			Base:  base.BaseWeb,
			Error: b.pageBuild.why,
		})
	}
	b.mu.Unlock()

	for _, sb := range []base.ServerBase{base.BaseServer, base.BaseWorker} {
		b.mu.Lock()
		st := b.scans[sb]
		b.mu.Unlock()
		if st != nil && st.kind == scanScanning {
			if err := waitChannelBounded(st.done, b.own, ctx); err != nil {
				return base.BaseComparison{}, err
			}
		}
		b.mu.Lock()
		now := b.scans[sb]
		if now != nil && now.kind == scanFailed {
			failed = append(failed, base.BaseComparisonFailure{
				Base:  sb,
				Error: now.err,
			})
		}
		b.mu.Unlock()
	}

	if len(failed) == 0 {
		return base.BaseComparison{Kind: "compared"}, nil
	}
	return base.BaseComparison{Kind: "not_compared", Failed: failed}, nil
}

// PageLate returns why the page's build is not waited for (past its deadline
// while still running), or ("", false) within its deadline or once ended.
func (b *BaseRecords) PageLate() (string, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.pageBuild.kind == pageLateState {
		return b.pageBuild.why, true
	}
	return "", false
}

// Record starts recording in the server's own work if not started yet and the
// server is still open.
func (b *BaseRecords) Record() {
	if b.own.Err() != nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.pageDone == nil {
		b.startLocked()
	}
}

func (b *BaseRecords) startLocked() chan struct{} {
	pageCh := make(chan struct{})
	b.pageDone = pageCh

	recorded := make(chan error, 1)
	go func() {
		err := b.recordPage()
		b.mu.Lock()
		b.pageBuild = pageBuildState{kind: pageEnded}
		b.mu.Unlock()
		recorded <- err
	}()

	deadlineCtx, cancel := b.mkTimeout(context.Background(), b.deadline)
	go func() {
		defer cancel()
		select {
		case err := <-recorded:
			b.mu.Lock()
			b.pageErr = err
			b.mu.Unlock()
		case <-deadlineCtx.Done():
			// Check if recorded finished in the same turn.
			select {
			case err := <-recorded:
				b.mu.Lock()
				b.pageErr = err
				b.mu.Unlock()
			default:
				b.mu.Lock()
				alreadyEnded := b.pageBuild.kind == pageEnded
				var why string
				if !alreadyEnded {
					why = lateMessage("the page's base build", b.deadline)
					b.pageBuild = pageBuildState{kind: pageLateState, why: why}
				}
				b.mu.Unlock()
				if !alreadyEnded && b.opts.Report != nil {
					b.opts.Report(base.BaseWeb, errors.New(why))
				}
			}
		}
		close(pageCh)
	}()

	for _, sb := range []base.ServerBase{base.BaseServer, base.BaseWorker} {
		b.startScanLocked(sb, pageCh)
	}
	return pageCh
}

func (b *BaseRecords) recordPage() error {
	built := b.opts.PageBuild(b.own)
	if b.own.Err() != nil {
		return nil
	}
	if built.Kind == "built" {
		return b.opts.Plugins.WatchBase(b.own, built.Inputs)
	}
	if b.opts.Report != nil {
		b.opts.Report(base.BaseWeb, built.Error)
	}
	absEntry, err := filepath.Abs(b.opts.PageEntry)
	if err != nil {
		absEntry = b.opts.PageEntry
	}
	return b.opts.Plugins.WatchBase(b.own, map[string]string{absEntry: NotBuiltHash})
}

func (b *BaseRecords) startScanLocked(sb base.ServerBase, pageCh <-chan struct{}) {
	entry := b.opts.Bootstrap
	execArgv := b.opts.ServerExecArgv
	if sb == base.BaseWorker {
		entry = b.opts.Worker.Entry
		execArgv = b.opts.Worker.ExecArgv
	}
	conditions := nodesurfaces.ProcessConditions(execArgv, b.opts.NodeOptions)
	done := make(chan struct{})
	st := &scanState{kind: scanScanning, done: done}
	b.scans[sb] = st

	go func() {
		defer close(done)
		select {
		case <-pageCh:
		case <-b.own.Done():
			return
		}
		if b.own.Err() != nil {
			return
		}
		deadlineCtx, cancel := b.mkTimeout(b.own, b.deadline)
		defer cancel()

		inputs, scanErr := b.scanNode(deadlineCtx, entry, conditions)
		if scanErr != nil {
			if b.own.Err() != nil {
				return
			}
			// Only attribute to deadline when the scan itself ended by its deadline.
			var why string
			var reportErr error
			if deadlineCtx.Err() != nil && b.own.Err() == nil {
				why = lateMessage("the scan", b.deadline)
				reportErr = errors.New(why)
			} else {
				why = scanErr.Error()
				reportErr = scanErr
			}
			b.mu.Lock()
			b.scans[sb] = &scanState{kind: scanFailed, err: why}
			b.mu.Unlock()
			if b.opts.Report != nil {
				b.opts.Report(sb, reportErr)
			}
			return
		}

		// Scan succeeded in time: add to plugins while keeping state as scanning
		// so Compared() waits until WatchBase settles. If WatchBase fails after
		// the scan answered in time, keep its error even if the scan deadline
		// passed meanwhile.
		edited := EditedSince(inputs, b.opts.LoadedAt)
		if err := b.opts.Plugins.WatchBase(b.own, edited); err != nil {
			if b.own.Err() != nil {
				return
			}
			b.mu.Lock()
			b.scans[sb] = &scanState{kind: scanFailed, err: err.Error()}
			b.mu.Unlock()
			if b.opts.Report != nil {
				b.opts.Report(sb, err)
			}
			return
		}
		b.mu.Lock()
		b.scans[sb] = &scanState{kind: scanRecorded}
		b.mu.Unlock()
	}()
}

func lateMessage(what string, d time.Duration) string {
	secs := int64(d / time.Second)
	if secs <= 0 {
		secs = BaseRecordMS / 1000
	}
	return fmt.Sprintf("%s took longer than %d s", what, secs)
}

func firstCanceledErr(own, caller context.Context) error {
	if own.Err() != nil {
		return context.Cause(own)
	}
	if caller.Err() != nil {
		return context.Cause(caller)
	}
	return nil
}

func waitChannelBounded(ch <-chan struct{}, own, caller context.Context) error {
	select {
	case <-ch:
		return nil
	case <-own.Done():
		return context.Cause(own)
	case <-caller.Done():
		return context.Cause(caller)
	}
}

// EditedSince returns a copy of inputs where any file whose mtime is strictly
// after loadedAt is replaced with a sentinel hash so edits between server start
// and scan still count as changed (upstream Chord surfaces editedSince).
func EditedSince(inputs map[string]string, loadedAt base.EpochMs) map[string]string {
	out := make(map[string]string, len(inputs))
	for p, hash := range inputs {
		info, err := os.Stat(p)
		if err == nil && info.ModTime().UnixMilli() > int64(loadedAt) {
			out[p] = "edited since start"
		} else {
			out[p] = hash
		}
	}
	return out
}

var relImportRe = regexp.MustCompile(`(?m)(?:import|export)\s+(?:[^'"]*?\s+from\s+)?['"](\.[^'"]+)['"]`)

// ScanNodeBaseInputs is the default NodeBaseScanner: recursively walks relative
// static imports from entry, validates basic syntax, and returns realPath -> SHA-256.
func ScanNodeBaseInputs(ctx context.Context, entry string, _ []string) (map[string]string, error) {
	visited := make(map[string]string)
	var walk func(file string) error
	walk = func(file string) error {
		if ctx.Err() != nil {
			return context.Cause(ctx)
		}
		realPath, err := filepath.EvalSymlinks(file)
		if err != nil {
			return err
		}
		if _, seen := visited[realPath]; seen {
			return nil
		}
		data, err := os.ReadFile(realPath)
		if err != nil {
			return err
		}
		if toks, ok := lexJSTS(string(data)); !ok || !checkBasicJSSyntax(toks) {
			return fmt.Errorf("p4: syntax error in %s", realPath)
		}
		visited[realPath] = BytesHash(data)
		dir := filepath.Dir(realPath)
		for _, m := range relImportRe.FindAllStringSubmatch(string(data), -1) {
			spec := m[1]
			target := filepath.Join(dir, filepath.FromSlash(spec))
			if err := walk(target); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(entry); err != nil {
		return nil, err
	}
	return visited, nil
}
