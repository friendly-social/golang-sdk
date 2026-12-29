package sdk

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

type linkEmailRequest struct {
	Email Email `json:"email"`
}

type confirmEmailRequest struct {
	Code EmailCode `json:"code"`
}

var (
	ErrEmailTaken = fmt.Errorf("invalid e-mail: already used by another user")
)

// LinkEmail links unverified e-mail to the user's account.
func (c *Client) LinkEmail(ctx context.Context, auth Authorization, email Email, locale EmailLocale) error {
	req := linkEmailRequest{
		Email: email,
	}

	httpReq, err := c.request(ctx, &auth, http.MethodPost, "/email/link", req)
	if err != nil {
		return fmt.Errorf("failed to link e-mail: %w", err)
	}

	httpReq.Header.Set("X-Locale", locale.Value())

	err = c.execute(httpReq, nil)
	if err != nil {
		var apiError APIError
		if errors.As(err, &apiError) && apiError.Code == http.StatusConflict {
			return fmt.Errorf("failed to link e-mail: %w", ErrEmailTaken)
		}

		return fmt.Errorf("failed to link e-mail: %w", err)
	}

	return nil
}

// ConfirmEmail confirms e-mail.
func (c *Client) ConfirmEmail(ctx context.Context, auth Authorization, code EmailCode) error {
	req := confirmEmailRequest{
		Code: code,
	}

	err := c.do(ctx, &auth, http.MethodPost, "/email/confirm", req, nil)
	if err != nil {
		return fmt.Errorf("failed to confirm e-mail: %w", err)
	}

	return nil
}

// UnlinkEmail unlinks currently linked e-mail.
func (c *Client) UnlinkEmail(ctx context.Context, auth Authorization) error {
	err := c.do(ctx, &auth, http.MethodPost, "/email/unlink", nil, nil)
	if err != nil {
		return fmt.Errorf("failed to unlink e-mail: %w", err)
	}

	return nil
}
