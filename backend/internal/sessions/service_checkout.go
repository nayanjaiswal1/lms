package sessions

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"github.com/mindforge/backend/internal/billing"
	"github.com/mindforge/backend/internal/payments"
)

type CheckoutSession struct {
	PurchaseID   string            `json:"purchase_id"`
	Provider     string            `json:"provider"`
	Status       string            `json:"status"`
	RedirectURL  string            `json:"redirect_url,omitempty"`
	ClientParams map[string]string `json:"client_params,omitempty"`
	AmountCents  int               `json:"amount_cents"`
	Currency     string            `json:"currency"`
}

func (s *Service) StartPackCheckout(ctx context.Context, orgID, userID, packID, providerName string) (CheckoutSession, error) {
	cfg, err := s.repo.GetConfig(ctx, orgID)
	if err != nil {
		return CheckoutSession{}, err
	}
	if !cfg.Enabled {
		return CheckoutSession{}, ErrBookingDisabled
	}

	pack, err := s.repo.GetPack(ctx, orgID, packID)
	if err != nil {
		return CheckoutSession{}, err
	}
	if !pack.Active {
		return CheckoutSession{}, fmt.Errorf("%w: this pack is no longer on sale", ErrInvalid)
	}

	gateways, err := s.providers.Candidates(ctx, userID, pack.Currency, providerName)
	if err != nil {
		return CheckoutSession{}, err
	}
	provider := gateways[0]

	var tax billing.Quote
	if s.repo.billing != nil {
		if tax, err = s.repo.billing.CheckoutQuote(ctx, userID, pack.PriceCents); err != nil {
			return CheckoutSession{}, err
		}
	}
	total := pack.PriceCents + tax.TaxCents

	pp := PackPurchase{
		OrgID: orgID, UserID: userID, PackID: pack.ID, Sessions: pack.Sessions,
		AmountCents: total, Currency: pack.Currency,
		Provider: provider.Name(), ProviderRef: "packcheckout_" + uuid.NewString(),
	}
	create := s.repo.CreatePackPurchase
	if pack.PriceCents == 0 {
		create = s.repo.CreateFreePackPurchase
	}
	purchase, err := create(ctx, pp)
	if err != nil {
		return CheckoutSession{}, err
	}

	if pack.PriceCents == 0 {
		if _, err := s.repo.CompletePurchase(ctx, purchase.ID, ""); err != nil {
			return CheckoutSession{}, err
		}
		return CheckoutSession{
			PurchaseID: purchase.ID, Provider: provider.Name(), Status: PurchaseStatusCompleted,
			AmountCents: 0, Currency: pack.Currency,
		}, nil
	}

	if s.repo.billing != nil {
		if err := s.repo.billing.AttachQuote(ctx, purchase.ID, tax); err != nil {
			return CheckoutSession{}, err
		}
	}

	params := payments.CheckoutParams{
		PurchaseID: purchase.ID,
		OrgID:      orgID,
		UserID:     userID,

		CourseID:    pack.ID,
		CourseTitle: pack.Name,
		AmountCents: total,
		Currency:    pack.Currency,
		SuccessURL:  s.frontendURL + "/sessions/credits?purchase_id=" + purchase.ID,
		CancelURL:   s.frontendURL + "/sessions/credits?checkout=cancelled",
	}
	provider, checkout, err := payments.TryCheckout(ctx, gateways, func(p payments.Provider) (payments.Checkout, error) {
		return p.CreateCheckout(ctx, params)
	})
	if err != nil {
		if markErr := s.repo.MarkPurchaseFailed(ctx, purchase.ID); markErr != nil {
			slog.Error("sessions: failed to mark pack purchase failed after checkout error",
				"purchase_id", purchase.ID, "err", markErr)
		}
		return CheckoutSession{}, fmt.Errorf("sessions: start pack checkout: %w", err)
	}
	if err := s.repo.SetPurchaseProviderRef(ctx, purchase.ID, provider.Name(), checkout.ProviderRef); err != nil {
		return CheckoutSession{}, err
	}

	return CheckoutSession{
		PurchaseID: purchase.ID, Provider: provider.Name(), Status: PurchaseStatusPending,
		RedirectURL: checkout.RedirectURL, ClientParams: checkout.ClientParams,
		AmountCents: total, Currency: pack.Currency,
	}, nil
}

type permanentErr struct{ error }

func (permanentErr) Permanent() bool { return true }

func (s *Service) ConfirmPackPurchase(ctx context.Context, providerName, providerRef, paymentRef string, amountCents int, currency string, succeeded bool) (bool, error) {
	purchase, err := s.repo.GetPurchaseByProviderRef(ctx, providerName, providerRef)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return false, nil
		}
		return false, err
	}

	if !succeeded {
		return true, s.repo.MarkPurchaseFailed(ctx, purchase.ID)
	}

	if amountCents != purchase.AmountCents || !strings.EqualFold(currency, purchase.Currency) {
		slog.Error("sessions: pack webhook amount/currency mismatch, purchase left pending",
			"purchase_id", purchase.ID, "expected_cents", purchase.AmountCents,
			"expected_currency", purchase.Currency, "got_cents", amountCents, "got_currency", currency)
		return true, permanentErr{fmt.Errorf("sessions: pack purchase %s: amount/currency mismatch", purchase.ID)}
	}

	transitioned, err := s.repo.CompletePurchase(ctx, purchase.ID, paymentRef)
	if err != nil {
		return true, err
	}
	if !transitioned {
		slog.Info("sessions: pack purchase already completed, webhook ignored", "purchase_id", purchase.ID)
	}
	return true, nil
}

func (s *Service) ReversePackPurchase(ctx context.Context, providerName, paymentRef string, amountCents int) (bool, error) {
	purchase, err := s.repo.GetPurchaseByPaymentRef(ctx, providerName, paymentRef)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	if amountCents > 0 && amountCents < purchase.AmountCents {
		return true, nil
	}
	return true, s.reverse(ctx, purchase)
}

func (s *Service) reverse(ctx context.Context, p PackPurchase) error {
	out, err := s.repo.ReversePurchase(ctx, p.ID)
	if err != nil {
		return err
	}
	if out.Shortfall > 0 {
		slog.Warn("sessions: pack reversal could not claw back spent credits",
			"purchase_id", p.ID, "user_id", p.UserID, "clawed_back", out.ClawedBack, "shortfall", out.Shortfall)
	}
	return nil
}

func (s *Service) RefundPack(ctx context.Context, orgID, purchaseID string) error {
	p, err := s.repo.GetOrgPurchase(ctx, orgID, purchaseID)
	if err != nil {
		return err
	}
	if p.Status != PurchaseStatusCompleted && p.Status != PurchaseStatusRefunding {
		return fmt.Errorf("%w: only a completed purchase can be refunded", ErrInvalid)
	}
	provider, err := s.providers.Get(p.Provider)
	if err != nil {
		return err
	}
	if p.PaymentRef == "" && p.AmountCents > 0 {
		return fmt.Errorf("%w: purchase has no payment reference to refund", ErrInvalid)
	}
	ok, err := s.repo.MarkPurchaseRefunding(ctx, p.ID)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: only a completed purchase can be refunded", ErrInvalid)
	}
	if p.AmountCents > 0 {
		if err := provider.Refund(ctx, p.PaymentRef, p.AmountCents); err != nil {
			return err
		}
	}
	return s.reverse(ctx, p)
}

func (s *Service) ListPacks(ctx context.Context, orgID string, activeOnly bool) ([]CreditPack, error) {
	return s.repo.ListPacks(ctx, orgID, activeOnly)
}

func (s *Service) SavePack(ctx context.Context, p CreditPack, actorID string) (CreditPack, error) {
	if l := len(p.Name); l < 1 || l > 120 {
		return CreditPack{}, fmt.Errorf("%w: name must be between 1 and 120 characters", ErrInvalid)
	}
	if p.Sessions < 1 || p.Sessions > 1000 {
		return CreditPack{}, fmt.Errorf("%w: a pack must contain between 1 and 1000 sessions", ErrInvalid)
	}
	if p.PriceCents < 0 {
		return CreditPack{}, fmt.Errorf("%w: price cannot be negative", ErrInvalid)
	}
	p.Currency = s.currency
	return s.repo.UpsertPack(ctx, p, actorID)
}
