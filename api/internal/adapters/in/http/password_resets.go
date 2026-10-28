package http

import (
	"context"
	"errors"

	"github.com/MarcosVOS/ia-study/api/internal/app/account"
)

// CreatePasswordReset asks for a password reset link (US-04); 202 whether the email has an
// account or not.
func (s *server) CreatePasswordReset(ctx context.Context, req CreatePasswordResetRequestObject) (CreatePasswordResetResponseObject, error) {
	err := s.accounts.RequestPasswordReset(ctx, req.Body.Email)
	if p, ok := validationProblem(ctx, err); ok {
		return CreatePasswordReset422ApplicationProblemPlusJSONResponse(p), nil
	}
	if err != nil {
		return nil, err
	}
	return CreatePasswordReset202Response{}, nil
}

// VerifyPasswordReset checks a password reset link before T-04 shows its form.
func (s *server) VerifyPasswordReset(ctx context.Context, req VerifyPasswordResetRequestObject) (VerifyPasswordResetResponseObject, error) {
	err := s.accounts.VerifyPasswordReset(ctx, req.Body.Token)
	if errors.Is(err, account.ErrPasswordResetInvalid) {
		return VerifyPasswordReset404ApplicationProblemPlusJSONResponse(newProblem(ctx, PasswordResetInvalid, "", nil)), nil
	}
	if err != nil {
		return nil, err
	}
	return VerifyPasswordReset204Response{}, nil
}

// RedeemPasswordReset sets the new password and logs in (US-04, RF-07).
func (s *server) RedeemPasswordReset(ctx context.Context, req RedeemPasswordResetRequestObject) (RedeemPasswordResetResponseObject, error) {
	u, token, err := s.accounts.RedeemPasswordReset(ctx, req.Body.Token, req.Body.Password)
	if p, ok := validationProblem(ctx, err); ok {
		return RedeemPasswordReset422ApplicationProblemPlusJSONResponse(p), nil
	}
	if errors.Is(err, account.ErrPasswordResetInvalid) {
		return RedeemPasswordReset404ApplicationProblemPlusJSONResponse(newProblem(ctx, PasswordResetInvalid, "", nil)), nil
	}
	if err != nil {
		return nil, err
	}
	cookie := s.sessionCookie(token)
	return RedeemPasswordReset201JSONResponse{LoggedInJSONResponse{Body: toUser(u), Headers: LoggedInResponseHeaders{SetCookie: &cookie}}}, nil
}
