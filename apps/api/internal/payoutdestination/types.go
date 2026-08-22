// Package payoutdestination owns where a seller's manual payout is sent, and
// the readiness projection that says whether a payout can be requested at all.
//
// Preloved never moves the money. What it owns is the instruction: a validated,
// normalised destination the seller controls, and an immutable snapshot of it on
// every payout request so that editing the destination later cannot redirect a
// transfer operations is already holding in its queue.
package payoutdestination

import (
	"errors"
	"time"
)

var (
	ErrNotSeller = errors.New("seller account required")
	// ErrNotSet is a distinct answer from "you are not a seller": the seller
	// exists and simply has not told us where to send money yet, which is a
	// state the payouts page renders rather than an error it reports.
	ErrNotSet = errors.New("payout destination not set")
)

// Kind is where a manual transfer is sent.
type Kind string

const (
	Bank      Kind = "bank"
	JazzCash  Kind = "jazzcash"
	Easypaisa Kind = "easypaisa"
)

func (k Kind) Known() bool { return k == Bank || k == JazzCash || k == Easypaisa }

// Draft is what a seller typed, before Go normalises it.
type Draft struct {
	Kind              string
	AccountHolderName string
	AccountIdentifier string
	BankName          string
}

// Destination carries the full account identifier. It is returned to operations,
// which cannot make the transfer without it, and to nobody else.
type Destination struct {
	Kind              Kind
	AccountHolderName string
	AccountIdentifier string
	BankName          string
	MaskedIdentifier  string
	UpdatedAt         time.Time
}

// Masked is the ordinary seller-facing read. A replacement write accepts the
// full identifier again; nothing needs to read it back in order to change it.
func (d Destination) Masked() Masked {
	return Masked{
		Kind: d.Kind, AccountHolderName: d.AccountHolderName,
		BankName: d.BankName, MaskedIdentifier: d.MaskedIdentifier, UpdatedAt: d.UpdatedAt,
	}
}

type Masked struct {
	Kind              Kind
	AccountHolderName string
	BankName          string
	MaskedIdentifier  string
	UpdatedAt         time.Time
}

// Readiness is the independent axes a seller sees on the payouts page. They are
// never collapsed into one flag: a seller can be phone-verified, selling, and
// holding a completed sale, and still have nowhere to be paid.
type Readiness struct {
	PhoneVerified bool
	Destination   *Masked
	CodEligible   bool
	// Blockers names every reason a payout request would be refused right now,
	// so the seller sees all of them at once rather than one per attempt.
	Blockers []string
}

// PayoutBlocked reports whether anything still stands in the way of a request.
func (r Readiness) PayoutBlocked() bool { return len(r.Blockers) > 0 }

const BlockerDestinationUnset = "payout_destination_missing"
