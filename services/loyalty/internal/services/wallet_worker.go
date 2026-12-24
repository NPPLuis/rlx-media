package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/wallet/apple"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/wallet/google"
)

const (
	// walletPoll is how often an idle worker looks for something to tell.
	walletPoll = time.Second
	// walletLease is how long a worker has a job to itself. It is longer than
	// the requests of a job can take.
	walletLease = 3 * time.Minute
	// A job that failed for a passing reason is tried again after walletBackoff,
	// then after twice as long each time, up to maxWalletBackoff.
	walletBackoff    = 5 * time.Second
	maxWalletBackoff = time.Hour
)

// The jobs for each wallet.
var (
	googleKinds = []string{models.JobGoogleClass, models.JobGoogleObject}
	appleKinds  = []string{models.JobApplePush}
)

// refusedError is a wallet's final no, with the reason it gave.
type refusedError struct {
	reason string
	err    error
}

func (e *refusedError) Error() string { return e.err.Error() }
func (e *refusedError) Unwrap() error { return e.err }

// WalletWorker tells one wallet what WalletQueue wrote down, one job at a time
// and always as things are when it gets to them, not as they were when the job
// was made.
type WalletWorker struct {
	wallets *WalletService
	store   *repositories.Store
	kinds   []string
	now     func() time.Time
}

// Workers returns a worker for each wallet that is configured, so that one
// that is slow or down does not hold up the other.
func (s *WalletService) Workers() []*WalletWorker {
	var workers []*WalletWorker
	if s.Google != nil {
		workers = append(workers, &WalletWorker{wallets: s, store: s.store, kinds: googleKinds, now: utcNow})
	}
	if s.Apple != nil {
		workers = append(workers, &WalletWorker{wallets: s, store: s.store, kinds: appleKinds, now: utcNow})
	}
	return workers
}

// Run carries out jobs until the context ends. It starts by trying the ones
// again that a wallet had refused: whoever restarts the service may have just
// put right what was wrong.
func (w *WalletWorker) Run(ctx context.Context) {
	if n, err := w.store.Wallet.Revive(ctx, w.kinds, w.now()); err != nil {
		slog.Error("could not take up the refused wallet jobs", "error", err)
	} else if n > 0 {
		slog.Info("trying the refused wallet jobs again", "count", n)
	}
	ticker := time.NewTicker(walletPoll)
	defer ticker.Stop()
	for {
		for ctx.Err() == nil && w.RunNext(ctx) {
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// RunNext carries out the job that has waited longest and reports whether
// there was one.
func (w *WalletWorker) RunNext(ctx context.Context) bool {
	now := w.now()
	job, err := w.store.Wallet.Claim(ctx, w.kinds, now, now.Add(walletLease))
	if errors.Is(err, repositories.ErrNotFound) {
		return false
	}
	if err != nil {
		if ctx.Err() == nil {
			slog.Error("could not take a wallet job", "error", err)
		}
		return false
	}
	log := slog.With("kind", job.Kind, "target", job.TargetID, "attempt", job.Attempts)

	err = w.tell(ctx, job)
	if ctx.Err() != nil {
		// The service is stopping. The job is free again when its lease ends.
		return false
	}
	var refused *refusedError
	switch {
	case err == nil:
		err = w.store.Wallet.Finish(ctx, job)
	case errors.As(err, &refused):
		log.Error("a wallet refused a change", "error", err)
		err = w.store.Wallet.Fail(ctx, job, w.now(), refused.reason)
	default:
		log.Warn("a wallet could not be told of a change", "error", err)
		err = w.store.Wallet.Retry(ctx, job, w.now().Add(backoff(job.Attempts)), "The wallet cannot be reached at the moment")
	}
	if err != nil {
		log.Error("could not store the end of a wallet job", "error", err)
	}
	return true
}

// backoff is how long to wait after so many attempts.
func backoff(attempts int) time.Duration {
	wait := walletBackoff
	for range attempts - 1 {
		if wait *= 2; wait >= maxWalletBackoff {
			return maxWalletBackoff
		}
	}
	return wait
}

func (w *WalletWorker) tell(ctx context.Context, job *models.WalletJob) error {
	var err error
	switch job.Kind {
	case models.JobGoogleClass:
		err = googleErr(w.tellGoogleProgram(ctx, job))
	case models.JobGoogleObject:
		err = googleErr(w.tellGoogleCard(ctx, job))
	case models.JobApplePush:
		err = appleErr(w.tellApple(ctx, job))
	default:
		err = fmt.Errorf("unknown kind of wallet job %q", job.Kind)
	}
	// What the job was about is gone, so there is nothing left to tell.
	if errors.Is(err, repositories.ErrNotFound) {
		return nil
	}
	return err
}

func (w *WalletWorker) tellGoogleProgram(ctx context.Context, job *models.WalletJob) error {
	program, err := w.store.Programs.FindAny(ctx, job.TargetID)
	if err != nil || program.ClosedAt != nil || program.Status == models.StatusDraft {
		return err
	}
	brand, err := brandName(ctx, w.store, program)
	if err != nil {
		return err
	}
	return w.wallets.putProgram(ctx, program, brand)
}

func (w *WalletWorker) tellGoogleCard(ctx context.Context, job *models.WalletJob) error {
	card, err := loadWalletCard(ctx, w.store, job.TargetID)
	if err != nil {
		return err
	}
	if card.card.DeletedAt != nil {
		return w.wallets.Google.DeleteCard(ctx, card.card.ID.String(), card.program.ID.String())
	}
	notify := job.Notify
	if notify {
		if notify, err = justEarned(ctx, w.store, card); err != nil {
			return err
		}
	}
	return w.wallets.Google.PutCard(ctx, w.wallets.addresses.googleCard(card), notify)
}

// googleErr tells Google's final refusals from what may pass.
func googleErr(err error) error {
	var refused *google.Error
	if errors.As(err, &refused) && !google.Temporary(err) {
		return &refusedError{reason: refused.Message, err: err}
	}
	return err
}

// tellApple asks the devices that hold a card to fetch it again.
func (w *WalletWorker) tellApple(ctx context.Context, job *models.WalletJob) error {
	devices, err := w.store.Apple.Devices(ctx, job.TargetID)
	if err != nil {
		return err
	}
	// One device that cannot be reached is no reason to leave out the rest.
	var last error
	for _, device := range devices {
		err := w.wallets.Apple.Push(ctx, device.PushToken)
		if errors.Is(err, apple.ErrGone) {
			err = w.store.Apple.Forget(ctx, &device)
		}
		if err != nil {
			last = err
		}
	}
	return last
}

// appleErr tells Apple's final refusals from what may pass.
func appleErr(err error) error {
	var refused *apple.PushError
	if errors.As(err, &refused) && !apple.Temporary(err) {
		return &refusedError{reason: refused.Reason, err: err}
	}
	return err
}
