package order

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"
)

// DemoProvider is the local licensed-provider stand-in. It still redirects to
// a separate hosted page and confirms through a provider-only token, so local
// development exercises the same trust boundary as a contracted adapter.
type DemoProvider struct {
	webOrigin string
}

// UnconfiguredProvider fails closed in production until a contracted EMI/PSP
// adapter is selected. It never returns the development simulator's URL.
type UnconfiguredProvider struct{}

func (UnconfiguredProvider) Name() string { return "unconfigured" }

func (UnconfiguredProvider) CreateHostedCheckout(context.Context, HostedCheckoutRequest) (HostedCheckout, error) {
	return HostedCheckout{}, ErrProviderUnavailable
}

func NewDemoProvider(webOrigin string) DemoProvider {
	return DemoProvider{webOrigin: strings.TrimRight(webOrigin, "/")}
}

func (DemoProvider) Name() string { return "demo_hosted" }

func (p DemoProvider) CreateHostedCheckout(_ context.Context, request HostedCheckoutRequest) (HostedCheckout, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return HostedCheckout{}, fmt.Errorf("generate provider token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(secret)
	digest := sha256.Sum256([]byte(token))
	query := url.Values{
		"attempt_id": []string{request.AttemptID.String()},
		"token":      []string{token},
	}
	return HostedCheckout{
		Reference:         "demo-" + request.AttemptID.String(),
		RedirectURL:       p.webOrigin + "/checkout/provider-demo?" + query.Encode(),
		AuthorizationHash: digest[:],
	}, nil
}
