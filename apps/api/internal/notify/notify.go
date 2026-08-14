// Package notify is the adapter boundary for outbound messages.
//
// Every partner in this stack gets replaced, so nothing calls an SMS or
// WhatsApp API directly. SMS is the channel for signup specifically: WhatsApp is
// the transactional channel for everything afterwards, but a first-time user has
// no established WhatsApp thread to receive a code in.
package notify

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

// Template identifies a message body. Bodies live in one registry rather than at
// call sites so that adding a notification without wiring its copy is a startup
// error instead of a silently blank SMS.
type Template string

const (
	TemplateOtpCode Template = "otp_code"
)

type Notification struct {
	To       string // E.164
	Template Template
	Params   map[string]string
}

// Channel is the swappable transport. Implementations must not block a request
// path; callers enqueue where latency matters.
type Channel interface {
	Name() string
	Send(ctx context.Context, n Notification) error
}

// templates is the one map. Render fails loudly on an unregistered template.
var templates = map[Template]struct {
	en string
	ur string
}{
	TemplateOtpCode: {
		en: "{code} is your Preloved code. It expires in {minutes} minutes. Never share it.",
		ur: "{code} آپ کا Preloved کوڈ ہے۔ یہ {minutes} منٹ میں ختم ہو جائے گا۔ کسی کو نہ بتائیں۔",
	},
}

// Render produces the message body for a template and locale.
func Render(t Template, locale string, params map[string]string) (string, error) {
	body, ok := templates[t]
	if !ok {
		return "", fmt.Errorf("notify: template %q is not registered", t)
	}
	text := body.en
	if locale == "ur" {
		text = body.ur
	}
	for key, val := range params {
		text = strings.ReplaceAll(text, "{"+key+"}", val)
	}
	if i := strings.Index(text, "{"); i >= 0 {
		return "", fmt.Errorf("notify: template %q has an unfilled placeholder near %q", t, text[i:])
	}
	return text, nil
}

// LogChannel writes messages to the log instead of sending them. It is the
// development transport and the seam a journey test asserts against.
type LogChannel struct {
	Log *slog.Logger
}

func (LogChannel) Name() string { return "log" }

func (c LogChannel) Send(_ context.Context, n Notification) error {
	body, err := Render(n.Template, n.Params["locale"], n.Params)
	if err != nil {
		return err
	}
	c.Log.Info("notification", "to", n.To, "template", n.Template, "body", body)
	return nil
}

// OtpOverSMS adapts a Channel to the narrow interface the account package
// declares for itself. The account package never imports this one.
type OtpOverSMS struct {
	Channel Channel
}

func (s OtpOverSMS) DispatchOtp(ctx context.Context, phone, code, locale string, ttl time.Duration) error {
	return s.Channel.Send(ctx, Notification{
		To:       phone,
		Template: TemplateOtpCode,
		Params: map[string]string{
			"code":    code,
			"minutes": fmt.Sprintf("%d", int(ttl.Minutes())),
			"locale":  locale,
		},
	})
}
