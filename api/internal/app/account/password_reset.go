package account

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/domain/user"
)

// ErrPasswordResetInvalid is the same answer for a link that is unknown, expired or used.
var ErrPasswordResetInvalid = errors.New("password reset link invalid")

// PasswordResetRequest asks the worker to create a link for an email, if it has an account.
type PasswordResetRequest struct {
	Email string `json:"email"`
}

func (PasswordResetRequest) Kind() string  { return "password_reset_request" }
func (PasswordResetRequest) Queue() string { return "email" }

// PasswordResetEmail asks the worker to send the email of a link.
type PasswordResetEmail struct {
	PasswordResetID uuid.UUID `json:"password_reset_id"`
}

func (PasswordResetEmail) Kind() string  { return "password_reset_email" }
func (PasswordResetEmail) Queue() string { return "email" }

// RequestPasswordReset validates the email and enqueues the request. It reads nothing, so
// an email with an account and one without run the same statements (door 2).
func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	email = user.NormalizeEmail(email)
	if err := user.ValidateEmail(email); err != nil {
		return &user.ValidationError{Fields: []user.FieldError{{Field: "email", Err: err}}}
	}
	return s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		return tx.Jobs().Enqueue(ctx, PasswordResetRequest{Email: email})
	})
}

// VerifyPasswordReset reports ErrPasswordResetInvalid unless token is of a usable link.
func (s *Service) VerifyPasswordReset(ctx context.Context, token string) error {
	if token == "" {
		return ErrPasswordResetInvalid
	}
	var valid bool
	err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		r, found, err := tx.Users().FindPasswordReset(ctx, hashToken(token), false)
		valid = found && r.Valid(s.now())
		return err
	})
	if err != nil {
		return err
	}
	if !valid {
		return ErrPasswordResetInvalid
	}
	return nil
}

// RedeemPasswordReset sets the new password with the link of token, uses every link of the
// user, ends every login session of the user and creates a new one, returning its token.
func (s *Service) RedeemPasswordReset(ctx context.Context, token, password string) (user.User, string, error) {
	if err := user.ValidatePassword(password); err != nil {
		return user.User{}, "", &user.ValidationError{Fields: []user.FieldError{{Field: "password", Err: err}}}
	}
	if token == "" {
		return user.User{}, "", ErrPasswordResetInvalid
	}
	// Hashed outside the transaction: it is the slow step.
	hash, err := s.passwords.Hash(password)
	if err != nil {
		return user.User{}, "", err
	}
	var (
		u            user.User
		sessionToken string
	)
	err = s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		now := s.now()
		r, found, err := tx.Users().FindPasswordReset(ctx, hashToken(token), true)
		if err != nil {
			return err
		}
		if !found || !r.Valid(now) {
			return ErrPasswordResetInvalid
		}
		if err := tx.Users().SetPassword(ctx, r.UserID, hash); err != nil {
			return err
		}
		if err := tx.Users().UsePasswordResets(ctx, r.UserID, now); err != nil {
			return err
		}
		if err := tx.Users().DeleteSessions(ctx, r.UserID); err != nil {
			return err
		}
		var session user.Session
		sessionToken, session, err = s.newSession(r.UserID)
		if err != nil {
			return err
		}
		if err := tx.Users().CreateSession(ctx, session); err != nil {
			return err
		}
		u, err = tx.Users().Get(ctx, r.UserID)
		return err
	})
	if err != nil {
		return user.User{}, "", err
	}
	return u, sessionToken, nil
}

// Resets runs the password reset jobs of the worker.
type Resets struct {
	uow        app.UnitOfWork
	mailer     app.Mailer
	webBaseURL string
	now        func() time.Time
}

// NewResets builds the jobs' use cases; links point at webBaseURL, the front-end's origin.
func NewResets(uow app.UnitOfWork, mailer app.Mailer, webBaseURL string) *Resets {
	return &Resets{uow: uow, mailer: mailer, webBaseURL: webBaseURL, now: time.Now}
}

// RunRequest creates a link for the account of email and enqueues its email, unless the
// email has no account or the account already has MaxPasswordResets links in the last
// PasswordResetWindow. The account's row stays locked until the end, so two requests of
// one account are counted one after the other.
func (r *Resets) RunRequest(ctx context.Context, email string) error {
	email = user.NormalizeEmail(email)
	return r.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		u, found, err := tx.Users().LockByEmail(ctx, email)
		if err != nil || !found {
			return err
		}
		n, err := tx.Users().CountPasswordResets(ctx, u.ID, r.now().Add(-user.PasswordResetWindow))
		if err != nil || n >= user.MaxPasswordResets {
			return err
		}
		reset := user.PasswordReset{ID: uuid.NewV7(), UserID: u.ID}
		if err := tx.Users().CreatePasswordReset(ctx, reset); err != nil {
			return err
		}
		return tx.Jobs().Enqueue(ctx, PasswordResetEmail{PasswordResetID: reset.ID})
	})
}

// SendEmail gives the link a new token, valid for PasswordResetTTL, and emails it. The token
// is committed before the send, so a failed send leaves a link no email carries, and the
// retry overwrites it. A link deleted meanwhile is skipped.
func (r *Resets) SendEmail(ctx context.Context, id uuid.UUID) error {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	var (
		to    string
		found bool
	)
	err := r.uow.Do(ctx, func(ctx context.Context, tx app.Tx) (err error) {
		to, found, err = tx.Users().PasswordResetEmail(ctx, id)
		if err != nil || !found {
			return err
		}
		return tx.Users().SetPasswordResetToken(ctx, id, hashToken(token), r.now().Add(user.PasswordResetTTL))
	})
	if err != nil || !found {
		return err
	}
	return r.mailer.Send(ctx, app.Message{
		To:      to,
		Subject: "Redefinir sua senha do IA Study",
		Text: "Olá,\n\n" +
			"Recebemos um pedido para redefinir a senha da sua conta no IA Study. Para criar uma senha nova, abra o link:\n\n" +
			r.webBaseURL + "/nova-senha#token=" + token + "\n\n" +
			"Ele vale por 1 hora e só pode ser usado uma vez.\n\n" +
			"Se você não pediu, ignore este e-mail: sua senha continua a mesma.\n",
	})
}
