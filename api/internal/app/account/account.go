// Package account holds the use cases of an account: sign up, log in, authenticate a
// request and log out (ADR-0006).
package account

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/domain/user"
)

var (
	// ErrInvalidCredentials is the same answer for an unknown email and a wrong password.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrUnauthenticated means no valid login session.
	ErrUnauthenticated = errors.New("unauthenticated")
)

// BlockedError refuses a login over the attempt limit; RetryAfter is the wait.
type BlockedError struct{ RetryAfter time.Duration }

func (e *BlockedError) Error() string {
	return fmt.Sprintf("too many attempts, retry after %s", e.RetryAfter)
}

// Service runs the account use cases.
type Service struct {
	uow       app.UnitOfWork
	passwords app.Passwords
	now       func() time.Time
	// fixedHash is verified when a login's email has no account, so that answer takes
	// as long as a wrong password.
	fixedHash string
}

// New builds the service; it hashes a random password once, for fixedHash.
func New(uow app.UnitOfWork, passwords app.Passwords) (*Service, error) {
	fixed, err := passwords.Hash(rand.Text())
	if err != nil {
		return nil, err
	}
	return &Service{uow: uow, passwords: passwords, now: time.Now, fixedHash: fixed}, nil
}

// SignUp creates the account and its first login session, returning the session token.
func (s *Service) SignUp(ctx context.Context, email, password string) (user.User, string, error) {
	email = user.NormalizeEmail(email)
	if err := user.ValidateCredentials(email, password); err != nil {
		return user.User{}, "", err
	}
	// Hashed outside the transaction: it is the slow step.
	hash, err := s.passwords.Hash(password)
	if err != nil {
		return user.User{}, "", err
	}
	u := user.User{ID: uuid.NewV7(), Email: email}
	token, session, err := s.newSession(u.ID)
	if err != nil {
		return user.User{}, "", err
	}
	err = s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		if err := tx.Users().Create(ctx, u, hash); err != nil {
			return err
		}
		return tx.Users().CreateSession(ctx, session)
	})
	if err != nil {
		return user.User{}, "", err
	}
	return u, token, nil
}

// LogIn checks the credentials within the attempt limit (RNF-19) and creates a login
// session, returning its token.
func (s *Service) LogIn(ctx context.Context, email, password string) (user.User, string, error) {
	email = user.NormalizeEmail(email)
	var fields []user.FieldError
	if email == "" {
		fields = append(fields, user.FieldError{Field: "email", Err: user.ErrRequired})
	}
	if password == "" {
		fields = append(fields, user.FieldError{Field: "password", Err: user.ErrRequired})
	}
	if fields != nil {
		return user.User{}, "", &user.ValidationError{Fields: fields}
	}

	now := s.now()
	var (
		u        user.User
		hash     string
		found    bool
		failures []time.Time
	)
	err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) (err error) {
		failures, err = tx.Users().RecentFailures(ctx, email, now.Add(-user.FailureWindow), user.MaxFailures)
		if err != nil {
			return err
		}
		u, hash, found, err = tx.Users().FindByEmail(ctx, email)
		return err
	})
	if err != nil {
		return user.User{}, "", err
	}
	if blocked, wait := user.Blocked(failures, now); blocked {
		return user.User{}, "", &BlockedError{RetryAfter: wait}
	}

	if !found {
		hash = s.fixedHash
	}
	ok, err := s.passwords.Verify(hash, password)
	if err != nil {
		return user.User{}, "", err
	}
	if !found || !ok {
		err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
			return tx.Users().RecordFailure(ctx, email, s.now())
		})
		if err != nil {
			return user.User{}, "", err
		}
		return user.User{}, "", ErrInvalidCredentials
	}

	token, session, err := s.newSession(u.ID)
	if err != nil {
		return user.User{}, "", err
	}
	err = s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		if err := tx.Users().CreateSession(ctx, session); err != nil {
			return err
		}
		return tx.Users().ClearFailures(ctx, email)
	})
	if err != nil {
		return user.User{}, "", err
	}
	return u, token, nil
}

// Authenticate finds the login session of token. An expired session is deleted. A
// session last used over an hour ago is touched, and refreshed reports it, so the
// cookie is sent again.
func (s *Service) Authenticate(ctx context.Context, token string) (userID uuid.UUID, refreshed bool, err error) {
	if token == "" {
		return uuid.UUID{}, false, ErrUnauthenticated
	}
	now := s.now()
	var valid bool
	err = s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		session, found, err := tx.Users().FindSession(ctx, hashToken(token))
		if err != nil || !found {
			return err
		}
		if session.Expired(now) {
			return tx.Users().DeleteSession(ctx, session.ID)
		}
		valid, userID = true, session.UserID
		if session.NeedsTouch(now) {
			refreshed = true
			return tx.Users().TouchSession(ctx, session.ID, now)
		}
		return nil
	})
	if err != nil {
		return uuid.UUID{}, false, err
	}
	if !valid {
		return uuid.UUID{}, false, ErrUnauthenticated
	}
	return userID, refreshed, nil
}

// LogOut deletes the login session of token, if there is one.
func (s *Service) LogOut(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		session, found, err := tx.Users().FindSession(ctx, hashToken(token))
		if err != nil || !found {
			return err
		}
		return tx.Users().DeleteSession(ctx, session.ID)
	})
}

// DeleteAccount deletes the account of id, confirmed with its password (US-05, RF-08).
// The password is verified between the two transactions, because Argon2id is the slow
// step and no transaction should stay open through it. A wrong password returns a field
// error on password and deletes nothing; an account that no longer exists is already
// what the caller asked for, so it returns nil.
func (s *Service) DeleteAccount(ctx context.Context, id uuid.UUID, password string) error {
	if password == "" {
		return &user.ValidationError{Fields: []user.FieldError{{Field: "password", Err: user.ErrRequired}}}
	}
	var (
		u     user.User
		hash  string
		found bool
	)
	err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) (err error) {
		u, hash, found, err = tx.Users().FindByID(ctx, id)
		return err
	})
	if err != nil || !found {
		return err
	}
	ok, err := s.passwords.Verify(hash, password)
	if err != nil {
		return err
	}
	if !ok {
		return &user.ValidationError{Fields: []user.FieldError{{Field: "password", Err: user.ErrInvalidPassword}}}
	}
	return s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		// Read before the delete and enqueued in this same transaction: the objects of
		// the student's PDFs leave the storage right after their rows leave the database
		// (RNF-23, ADR-0007), and a transaction that does not commit enqueues nothing.
		pdfs, err := tx.Documents().IDsOfUser(ctx, id)
		if err != nil {
			return err
		}
		for _, pdf := range pdfs {
			if err := tx.Jobs().Enqueue(ctx, document.DeleteObject{DocumentID: pdf}); err != nil {
				return err
			}
		}
		// users cascades to everything the student owns; login_attempts has no foreign
		// key to cascade through, so its rows go by email (RF-08).
		if err := tx.Users().Delete(ctx, id); err != nil {
			return err
		}
		return tx.Users().ClearFailures(ctx, u.Email)
	})
}

// Me returns the user of id.
func (s *Service) Me(ctx context.Context, id uuid.UUID) (u user.User, err error) {
	err = s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		u, err = tx.Users().Get(ctx, id)
		return err
	})
	return u, err
}

// newSession makes a token of 32 random bytes, in base64url for the cookie, and the
// session that stores only its SHA-256.
func (s *Service) newSession(userID uuid.UUID) (string, user.Session, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", user.Session{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	return token, user.Session{ID: uuid.NewV7(), UserID: userID, TokenHash: hashToken(token), LastUsedAt: s.now()}, nil
}

func hashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}
