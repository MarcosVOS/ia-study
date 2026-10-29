package http

import (
	"context"
	"errors"
	"log/slog"
	"math"
	nethttp "net/http"
	"uuid"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/MarcosVOS/ia-study/api/internal/app/account"
	"github.com/MarcosVOS/ia-study/api/internal/domain/user"
)

// The login session cookie (ADR-0006): 30 days, sent only to the API.
const (
	sessionCookieName = "session"
	sessionMaxAge     = 30 * 24 * 60 * 60
)

// sessionCookie is the Set-Cookie value carrying token; an empty token clears it.
func (s *server) sessionCookie(token string) string {
	c := nethttp.Cookie{
		Name: sessionCookieName, Value: token, Path: "/api",
		HttpOnly: true, SameSite: nethttp.SameSiteLaxMode, Secure: !s.insecureCookie, MaxAge: sessionMaxAge,
	}
	if token == "" {
		c.MaxAge = -1 // Max-Age=0
	}
	return c.String()
}

var fieldCodes = map[error]FieldErrorCode{
	user.ErrRequired:        Required,
	user.ErrInvalidFormat:   InvalidFormat,
	user.ErrTooShort:        TooShort,
	user.ErrTooLong:         TooLong,
	user.ErrInvalidPassword: InvalidPassword,
}

// validationProblem turns the domain's field errors into a 422 problem, or reports false.
func validationProblem(ctx context.Context, err error) (Problem, bool) {
	var ve *user.ValidationError
	if !errors.As(err, &ve) {
		return Problem{}, false
	}
	errs := make([]FieldError, len(ve.Fields))
	for i, f := range ve.Fields {
		errs[i] = FieldError{Field: f.Field, Code: fieldCodes[f.Err]}
	}
	return newProblem(ctx, ValidationFailed, "", errs), true
}

func toUser(u user.User) User { return User{Id: openapi_types.UUID(u.ID), Email: u.Email} }

// CreateUser signs up and logs in (US-01).
func (s *server) CreateUser(ctx context.Context, req CreateUserRequestObject) (CreateUserResponseObject, error) {
	u, token, err := s.accounts.SignUp(ctx, req.Body.Email, req.Body.Password)
	if p, ok := validationProblem(ctx, err); ok {
		return CreateUser422ApplicationProblemPlusJSONResponse(p), nil
	}
	if errors.Is(err, user.ErrEmailTaken) {
		return CreateUser409ApplicationProblemPlusJSONResponse(newProblem(ctx, EmailTaken, "", nil)), nil
	}
	if err != nil {
		return nil, err
	}
	cookie := s.sessionCookie(token)
	return CreateUser201JSONResponse{LoggedInJSONResponse{Body: toUser(u), Headers: LoggedInResponseHeaders{SetCookie: &cookie}}}, nil
}

// CreateSession logs in (US-02, RNF-19).
func (s *server) CreateSession(ctx context.Context, req CreateSessionRequestObject) (CreateSessionResponseObject, error) {
	u, token, err := s.accounts.LogIn(ctx, req.Body.Email, req.Body.Password)
	if p, ok := validationProblem(ctx, err); ok {
		return CreateSession422ApplicationProblemPlusJSONResponse(p), nil
	}
	if errors.Is(err, account.ErrInvalidCredentials) {
		return CreateSession401ApplicationProblemPlusJSONResponse(newProblem(ctx, InvalidCredentials, "", nil)), nil
	}
	var blocked *account.BlockedError
	if errors.As(err, &blocked) {
		// Rounded up, so a client never retries early.
		wait := int(math.Ceil(blocked.RetryAfter.Seconds()))
		return CreateSession429ApplicationProblemPlusJSONResponse{
			Body:    newProblem(ctx, TooManyAttempts, "", nil),
			Headers: CreateSession429ResponseHeaders{RetryAfter: &wait},
		}, nil
	}
	if err != nil {
		return nil, err
	}
	cookie := s.sessionCookie(token)
	return CreateSession201JSONResponse{LoggedInJSONResponse{Body: toUser(u), Headers: LoggedInResponseHeaders{SetCookie: &cookie}}}, nil
}

// DeleteCurrentSession logs out (US-03); without a valid session it still clears the cookie.
func (s *server) DeleteCurrentSession(ctx context.Context, req DeleteCurrentSessionRequestObject) (DeleteCurrentSessionResponseObject, error) {
	if err := s.accounts.LogOut(ctx, deref(req.Params.Session)); err != nil {
		return nil, err
	}
	cleared := s.sessionCookie("")
	return DeleteCurrentSession204Response{Headers: DeleteCurrentSession204ResponseHeaders{SetCookie: &cleared}}, nil
}

// GetMe answers the user of the login session.
func (s *server) GetMe(ctx context.Context, _ GetMeRequestObject) (GetMeResponseObject, error) {
	u, err := s.accounts.Me(ctx, currentUserID(ctx))
	if err != nil {
		return nil, err
	}
	return GetMe200JSONResponse(toUser(u)), nil
}

// DeleteOwnAccount deletes the account, confirmed with the password (US-05). A wrong
// password is a 422 on the field and not a 401, so the student stays logged in with the
// error on M-08 (docs/api-map.md#contas).
func (s *server) DeleteOwnAccount(ctx context.Context, req DeleteOwnAccountRequestObject) (DeleteOwnAccountResponseObject, error) {
	err := s.accounts.DeleteAccount(ctx, currentUserID(ctx), req.Body.Password)
	if p, ok := validationProblem(ctx, err); ok {
		return DeleteOwnAccount422ApplicationProblemPlusJSONResponse(p), nil
	}
	if err != nil {
		return nil, err
	}
	cleared := s.sessionCookie("")
	return DeleteOwnAccount204Response{Headers: DeleteOwnAccount204ResponseHeaders{SetCookie: &cleared}}, nil
}

type userIDKey struct{}

// currentUserID is the user the authentication middleware put in the context.
func currentUserID(ctx context.Context) uuid.UUID {
	id, _ := ctx.Value(userIDKey{}).(uuid.UUID)
	return id
}

// authenticate lets through the operations the contract marks `security: []`; the
// others need a valid login session (door 5). The generated wrapper puts SessionScopes
// in the context of every operation the contract secures.
func authenticate(s *server, logger *slog.Logger) MiddlewareFunc {
	return func(next nethttp.Handler) nethttp.Handler {
		return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
			if r.Context().Value(SessionScopes) == nil {
				next.ServeHTTP(w, r)
				return
			}
			var token string
			if c, err := r.Cookie(sessionCookieName); err == nil {
				token = c.Value
			}
			id, refreshed, err := s.accounts.Authenticate(r.Context(), token)
			if errors.Is(err, account.ErrUnauthenticated) {
				writeProblem(w, r, newProblem(r.Context(), Unauthenticated, "", nil))
				return
			}
			if err != nil {
				internalError(w, r, logger, err.Error(), nil)
				return
			}
			if refreshed {
				w.Header().Add("Set-Cookie", s.sessionCookie(token))
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userIDKey{}, id)))
		})
	}
}
