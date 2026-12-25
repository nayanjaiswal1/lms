package mentoring

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/mindforge/backend/internal/billing"
	"github.com/mindforge/backend/internal/coupons"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/payments"
	"github.com/mindforge/backend/internal/ppp"
	"github.com/mindforge/backend/internal/tickets"
)

func newPendingProviderRef() string {
	return "checkout_" + uuid.NewString()
}

func (s *Service) StartCheckout(ctx context.Context, req courses.CheckoutRequest) (courses.CheckoutSession, error) {
	course, err := s.coursesRepo.GetCourse(ctx, req.OrgID, req.CourseID)
	if err != nil {
		return courses.CheckoutSession{}, fmt.Errorf("mentoring.StartCheckout: %w", err)
	}
	if course.IsFree || course.PriceCents <= 0 {
		return courses.CheckoutSession{}, fmt.Errorf("%w: course is free", ErrInvalid)
	}

	if course.Status != courses.StatusPublished {
		return courses.CheckoutSession{}, courses.ErrNotFound
	}

	if req.Gift != nil {
		if err := s.checkGift(&req); err != nil {
			return courses.CheckoutSession{}, err
		}
	} else {
		hasCompleted, err := s.repo.HasCompletedPurchase(ctx, req.UserID, req.CourseID)
		if err != nil {
			return courses.CheckoutSession{}, fmt.Errorf("mentoring.StartCheckout: %w", err)
		}
		if hasCompleted {
			return courses.CheckoutSession{}, ErrAlreadyPurchased
		}
	}

	gateways, err := s.providers.Candidates(ctx, req.UserID, s.currency, req.Provider)
	if err != nil {
		return courses.CheckoutSession{}, fmt.Errorf("mentoring.StartCheckout: %w", err)
	}
	provider := gateways[0]

	var couponID *string
	var coupon *coupons.Coupon
	discountCents := 0
	if req.CouponCode != "" {
		c, cErr := s.coupons.Validate(ctx, req.OrgID, req.UserID, req.CourseID, coupons.NormalizeCode(req.CouponCode), course.PriceCents)
		if cErr != nil {
			return courses.CheckoutSession{}, cErr
		}
		discountCents = coupons.DiscountCents(c, course.PriceCents)
		couponID = &c.ID
		coupon = &c

		if err := s.repo.ExpireStaleCouponHolds(ctx, req.UserID, c.ID); err != nil {
			return courses.CheckoutSession{}, fmt.Errorf("mentoring.StartCheckout: %w", err)
		}
	}
	quote := ppp.Quote{OriginalCents: course.PriceCents, AmountCents: course.PriceCents}
	if s.pricing != nil && req.Gift == nil {
		if quote, err = s.pricing.QuoteCourse(ctx, req.OrgID, req.CourseID, course.PriceCents); err != nil {
			return courses.CheckoutSession{}, fmt.Errorf("mentoring.StartCheckout: %w", err)
		}
	}
	price := ppp.Best(course.PriceCents, quote, discountCents)
	if price.DiscountType != ppp.DiscountTypeCoupon {
		couponID, coupon = nil, nil
	}
	var tax billing.Quote
	if s.billing != nil {
		if tax, err = s.billing.CheckoutQuote(ctx, req.UserID, price.AmountCents); err != nil {
			return courses.CheckoutSession{}, err
		}
	}
	finalAmount := price.AmountCents + tax.TaxCents
	discountCents = price.DiscountCents
	var discountType, country *string
	if price.DiscountType != "" {
		discountType = &price.DiscountType
	}
	if quote.Country != "" {
		country = &quote.Country
	}
	originalCents := course.PriceCents

	productType := productCourse
	if req.Gift != nil {
		productType = billing.ProductGift
	}
	purchase, err := Purchase{}, ErrNotFound
	if req.Gift == nil {
		purchase, err = s.repo.GetLivePendingPurchase(ctx, req.UserID, req.CourseID, provider.Name(), couponID, finalAmount)
	}
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			return courses.CheckoutSession{}, err
		}

		txErr := s.repo.tx(ctx, func(tx pgx.Tx) error {
			if coupon != nil {
				lock, lockErr := s.repo.LockCouponForCheckoutTx(ctx, tx, coupon.ID, req.UserID)
				if lockErr != nil {
					return lockErr
				}
				if lock.userOpen >= lock.maxPerUser {
					return coupons.ErrUserLimit
				}
				if coupon.MaxRedemptions != nil && lock.redeemed+lock.held >= *coupon.MaxRedemptions {
					return coupons.ErrExhausted
				}
			}
			var pErr error
			purchase, pErr = s.repo.CreatePurchaseTx(ctx, tx, Purchase{
				OrgID: req.OrgID, UserID: req.UserID, CourseID: req.CourseID,
				AmountCents: finalAmount, DiscountCents: discountCents, Currency: s.currency,
				Provider: provider.Name(), ProviderRef: newPendingProviderRef(), CouponID: couponID,
				Country: country, AppliedPPPPercent: price.PPPPercent, OriginalAmountCents: &originalCents, DiscountType: discountType, ProductType: productType,
			})
			if pErr != nil || req.Gift == nil {
				return pErr
			}
			return s.billing.AddGiftTx(ctx, tx, purchase.ID, req.OrgID, req.CourseID, *req.Gift)
		})
		if txErr != nil {
			return courses.CheckoutSession{}, txErr
		}
	}

	if s.billing != nil {
		if err := s.billing.AttachQuote(ctx, purchase.ID, tax); err != nil {
			return courses.CheckoutSession{}, err
		}
	}

	if finalAmount == 0 {
		return s.completeZeroTotalCheckout(ctx, purchase, discountCents)
	}

	params := payments.CheckoutParams{
		PurchaseID: purchase.ID, OrgID: req.OrgID, UserID: req.UserID, CourseID: req.CourseID,
		CourseTitle: course.Title, AmountCents: finalAmount, Currency: s.currency,
		SuccessURL: s.frontendURL + "/courses/" + course.Slug + "/checkout/return?purchase_id=" + purchase.ID,
		CancelURL:  s.frontendURL + "/courses/" + course.Slug + "?checkout=cancelled",

		RequireBillingCountry: price.PPPPercent > 0,
	}
	provider, checkout, err := payments.TryCheckout(ctx, gateways, func(p payments.Provider) (payments.Checkout, error) {
		return p.CreateCheckout(ctx, params)
	})
	if err != nil {
		if markErr := s.repo.MarkPurchaseFailed(ctx, purchase.ID); markErr != nil {
			slog.Error("mentoring: failed to mark purchase failed after checkout creation error", "purchase_id", purchase.ID, "err", markErr)
		}
		return courses.CheckoutSession{}, fmt.Errorf("mentoring: start checkout: %w", err)
	}
	if err := s.repo.SetProviderRef(ctx, purchase.ID, provider.Name(), checkout.ProviderRef); err != nil {
		return courses.CheckoutSession{}, err
	}

	return courses.CheckoutSession{
		PurchaseID: purchase.ID, Provider: provider.Name(), Status: PurchaseStatusPending,
		RedirectURL: checkout.RedirectURL, ClientParams: checkout.ClientParams,
		AmountCents: finalAmount, DiscountCents: discountCents, Currency: s.currency,
		DiscountType: price.DiscountType, PPPPercent: price.PPPPercent, TaxCents: tax.TaxCents,
	}, nil
}

func (s *Service) checkGift(req *courses.CheckoutRequest) error {
	if s.billing == nil {
		return fmt.Errorf("%w: gifts are not available", ErrInvalid)
	}
	if req.CouponCode != "" {
		return billing.FieldError{"coupon_code": "Coupons can't be used on gifts."}
	}
	return req.Gift.Validate()
}

func (s *Service) completeZeroTotalCheckout(ctx context.Context, purchase Purchase, discountCents int) (courses.CheckoutSession, error) {
	eventID := "zero_total_" + purchase.ID

	payload, err := json.Marshal(map[string]string{
		"kind": "zero_total", "purchase_id": purchase.ID, "provider_ref": purchase.ProviderRef,
	})
	if err != nil {
		return courses.CheckoutSession{}, fmt.Errorf("mentoring: zero-total payload: %w", err)
	}
	eventRowID, shouldProcess, err := s.repo.InsertPaymentEvent(ctx, purchase.Provider, eventID, "zero_total", purchase.ProviderRef, &purchase.ID, payload)
	if err != nil {
		return courses.CheckoutSession{}, fmt.Errorf("mentoring.completeZeroTotalCheckout: %w", err)
	}
	if shouldProcess {
		if _, _, err := s.confirmPurchase(ctx, purchase, "", eventRowID); err != nil {
			return courses.CheckoutSession{}, fmt.Errorf("mentoring.completeZeroTotalCheckout: %w", err)
		}
	}
	return courses.CheckoutSession{
		PurchaseID: purchase.ID, Provider: purchase.Provider, Status: PurchaseStatusCompleted,
		AmountCents: 0, DiscountCents: discountCents, Currency: s.currency,
	}, nil
}

func (s *Service) PurchaseStatus(ctx context.Context, orgID, userID, courseID string) (courses.PurchaseStatus, error) {
	p, err := s.repo.GetLatestPurchase(ctx, orgID, userID, courseID)
	if err != nil {
		return courses.PurchaseStatus{}, fmt.Errorf("mentoring.PurchaseStatus: %w", err)
	}
	enrolled, err := s.coursesRepo.IsEnrolled(ctx, userID, courseID)
	if err != nil {
		return courses.PurchaseStatus{}, fmt.Errorf("mentoring: purchase status: check enrollment: %w", err)
	}
	return courses.PurchaseStatus{PurchaseID: p.ID, Status: p.Status, Enrolled: enrolled, Reason: p.FailureReason}, nil
}

func (s *Service) GetReceipt(ctx context.Context, orgID, userID, purchaseID string) (courses.Receipt, error) {
	p, err := s.repo.GetPurchase(ctx, orgID, purchaseID)
	if err != nil {
		return courses.Receipt{}, fmt.Errorf("mentoring.GetReceipt: %w", err)
	}
	if p.UserID != userID {
		return courses.Receipt{}, ErrNotFound
	}
	return courses.Receipt{
		PurchaseID: p.ID, ReceiptNumber: p.ReceiptNumber, CourseID: p.CourseID,
		AmountCents: p.AmountCents, DiscountCents: p.DiscountCents, Currency: p.Currency,
		Provider: p.Provider, Status: p.Status, PurchasedAt: p.PurchasedAt,
	}, nil
}

func (s *Service) Refund(ctx context.Context, orgID, purchaseID string) error {
	p, err := s.repo.GetPurchase(ctx, orgID, purchaseID)
	if err != nil {
		return fmt.Errorf("mentoring.Refund: %w", err)
	}
	if p.Status != PurchaseStatusCompleted && p.Status != PurchaseStatusRefunding {
		return &clientErr{msg: "only a completed purchase can be refunded"}
	}
	if p.PaymentRef == nil || *p.PaymentRef == "" {
		return &clientErr{msg: "purchase has no payment reference to refund"}
	}

	if p.ProductType == billing.ProductGift && s.billing != nil {
		used, err := s.billing.GiftUsed(ctx, p.ID)
		if err != nil {
			return err
		}
		if used {
			return &clientErr{msg: "this gift was already used, so it can't be refunded"}
		}
	}

	provider, err := s.providers.Get(p.Provider)
	if err != nil {
		return fmt.Errorf("mentoring.Refund: %w", err)
	}

	ok, err := s.repo.MarkPurchaseRefunding(ctx, p.ID)
	if err != nil {
		return fmt.Errorf("mentoring.Refund: %w", err)
	}
	if !ok {
		return &clientErr{msg: "only a completed purchase can be refunded"}
	}
	amount := p.AmountCents
	if s.billing != nil {
		credited, err := s.billing.Credited(ctx, p.ID)
		if err != nil {
			return err
		}
		amount -= credited
	}
	if err := provider.Refund(ctx, *p.PaymentRef, amount); err != nil {
		return fmt.Errorf("mentoring.Refund: %w", err)
	}

	return s.revokePurchase(ctx, p, "")
}

func (s *Service) revokePurchase(ctx context.Context, p Purchase, eventRowID string) error {
	return s.repo.tx(ctx, func(tx pgx.Tx) error {
		_, transitioned, err := s.repo.MarkPurchaseRefundedTx(ctx, tx, p.ID)
		if err != nil {
			return err
		}
		if transitioned {
			if err := s.revokeAccessTx(ctx, tx, p); err != nil {
				return err
			}
			if s.billing != nil {
				rest := func(credited int) int { return p.AmountCents - credited }
				if _, err := s.billing.RefundedTx(ctx, tx, p.ID, rest); err != nil {
					return err
				}
			}
			if err := coupons.ReleaseTx(ctx, tx, p.ID); err != nil {
				return err
			}
		}

		if eventRowID != "" {
			return s.repo.MarkPaymentEventProcessedTx(ctx, tx, eventRowID, p.ID)
		}
		return nil
	})
}

func (s *Service) revokeAccessTx(ctx context.Context, tx pgx.Tx, p Purchase) error {
	owner := p.UserID
	if p.ProductType == billing.ProductGift {
		if s.billing == nil {
			return nil
		}
		redeemedBy, err := s.billing.VoidGiftTx(ctx, tx, p.ID)
		if err != nil || redeemedBy == nil {
			return err
		}
		owner = *redeemedBy
	}
	return s.coursesRepo.RevokeEnrollmentTx(ctx, tx, owner, p.CourseID)
}

func (s *Service) partialRefund(ctx context.Context, p Purchase, ev payments.Event, eventRowID string) error {
	if s.billing == nil || (p.Status != PurchaseStatusCompleted && p.Status != PurchaseStatusRefunding) {
		return s.repo.MarkPaymentEventProcessed(ctx, eventRowID)
	}
	full := false
	err := s.repo.tx(ctx, func(tx pgx.Tx) error {
		var err error
		full, err = s.billing.RefundedTx(ctx, tx, p.ID, func(credited int) int {
			if ev.AmountIsTotal {
				return ev.AmountCents - credited
			}
			return ev.AmountCents
		})
		if err != nil {
			return err
		}
		return s.repo.MarkPaymentEventProcessedTx(ctx, tx, eventRowID, p.ID)
	})
	if err != nil {
		return s.failEvent(ctx, eventRowID, "partial refund: "+err.Error(), err)
	}
	if full {
		return s.revokePurchase(ctx, p, "")
	}
	return nil
}

func (s *Service) handleReversal(ctx context.Context, providerName string, ev payments.Event, eventRowID string) error {
	if ev.PaymentRef == "" {
		return s.repo.MarkPaymentEventError(ctx, eventRowID, "reversal event without a payment reference")
	}
	p, err := s.repo.GetPurchaseByPaymentRef(ctx, providerName, ev.PaymentRef)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return s.reversePack(ctx, providerName, ev, eventRowID)
		}
		return s.failEvent(ctx, eventRowID, "lookup purchase for reversal: "+err.Error(), err)
	}
	if ev.AmountCents > 0 && ev.AmountCents < p.AmountCents {
		return s.partialRefund(ctx, p, ev, eventRowID)
	}
	if err := s.revokePurchase(ctx, p, eventRowID); err != nil {
		return s.failEvent(ctx, eventRowID, "revoke purchase: "+err.Error(), err)
	}
	return nil
}

func (s *Service) reversePack(ctx context.Context, providerName string, ev payments.Event, eventRowID string) error {
	if s.packs != nil {
		matched, err := s.packs.ReversePackPurchase(ctx, providerName, ev.PaymentRef, ev.AmountCents)
		if err != nil {
			return s.failEvent(ctx, eventRowID, "reverse credit pack: "+err.Error(), err)
		}
		if matched {
			return s.repo.MarkPaymentEventProcessed(ctx, eventRowID)
		}
	}
	if s.subscriptions != nil {
		matched, err := s.subscriptions.RecordRefund(ctx, providerName, ev)
		if err != nil {
			return s.failEvent(ctx, eventRowID, "subscription refund: "+err.Error(), err)
		}
		if matched {
			return s.repo.MarkPaymentEventProcessed(ctx, eventRowID)
		}
	}
	slog.Error("mentoring: refund/dispute for unknown purchase", "provider", providerName, "payment_ref", ev.PaymentRef, "event_type", ev.Type)
	return s.repo.MarkPaymentEventError(ctx, eventRowID, "no purchase for payment_ref")
}

func (s *Service) HandleWebhook(ctx context.Context, providerName string, rawBody []byte, h http.Header) error {
	provider, err := s.providers.Get(providerName)
	if err != nil {
		return fmt.Errorf("mentoring.HandleWebhook: %w", err)
	}

	ev, err := provider.ParseWebhook(rawBody, h)
	if err != nil {
		return fmt.Errorf("mentoring.HandleWebhook: %w", err)
	}

	eventRowID, shouldProcess, err := s.repo.InsertPaymentEvent(ctx, provider.Name(), ev.ID, ev.Type, ev.ProviderRef, nil, ev.Raw)
	if err != nil {
		return fmt.Errorf("mentoring.HandleWebhook: %w", err)
	}
	if !shouldProcess {
		return nil
	}
	return s.processEvent(ctx, provider.Name(), ev, eventRowID)
}

var (
	ErrNotReplayable = errors.New("mentoring: payment event is not replayable")

	errNoSubscriptions = errors.New("mentoring: subscription events are not wired")
)

func (s *Service) ReplayEvent(ctx context.Context, eventRowID string) (string, error) {
	row, err := s.repo.ClaimPaymentEventForReplay(ctx, eventRowID)
	if err != nil {
		return "", err
	}
	provider, err := s.providers.Get(row.Provider)
	if err != nil {
		return "", fmt.Errorf("mentoring.ReplayEvent: %w", err)
	}
	replayer, ok := provider.(payments.Replayer)
	if !ok {
		return "", fmt.Errorf("mentoring.ReplayEvent: provider %s cannot replay stored events", row.Provider)
	}
	ev, err := replayer.ParseStored(row.Payload, row.EventID)
	if err != nil {
		return "", s.failEvent(ctx, eventRowID, "replay: decode stored payload: "+err.Error(), err)
	}
	if err := s.processEvent(ctx, row.Provider, ev, eventRowID); err != nil {
		return err.Error(), nil
	}
	return s.repo.PaymentEventOutcome(ctx, eventRowID)
}

func (s *Service) processEvent(ctx context.Context, providerName string, ev payments.Event, eventRowID string) error {
	if ev.Status == payments.StatusIgnored {
		return s.repo.MarkPaymentEventProcessed(ctx, eventRowID)
	}

	if ev.Status == payments.StatusSubscription {
		if s.subscriptions == nil {
			return s.failEvent(ctx, eventRowID, errNoSubscriptions.Error(), errNoSubscriptions)
		}
		if err := s.subscriptions.ApplyEvent(ctx, providerName, *ev.Subscription, eventRowID); err != nil {
			return s.failEvent(ctx, eventRowID, "apply subscription event: "+err.Error(), err)
		}
		return nil
	}

	if ev.Status == payments.StatusRefunded {
		return s.handleReversal(ctx, providerName, ev, eventRowID)
	}

	p, err := s.repo.GetPurchaseByProviderRef(ctx, providerName, ev.ProviderRef)
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			return err
		}

		if s.packs != nil {
			matched, packErr := s.packs.ConfirmPackPurchase(ctx, providerName, ev.ProviderRef,
				ev.PaymentRef, ev.AmountCents, ev.Currency, ev.Status == payments.StatusSucceeded)
			if packErr != nil {
				slog.Error("mentoring: session pack confirmation failed",
					"provider", providerName, "provider_ref", ev.ProviderRef, "err", packErr)
				msg := "session pack confirmation failed: " + packErr.Error()

				var perm interface{ Permanent() bool }
				if errors.As(packErr, &perm) && perm.Permanent() {
					return s.repo.MarkPaymentEventError(ctx, eventRowID, msg)
				}
				return s.failEvent(ctx, eventRowID, msg, packErr)
			}
			if matched {
				return s.repo.MarkPaymentEventProcessed(ctx, eventRowID)
			}
		}
		slog.Error("mentoring: webhook for unknown purchase", "provider", providerName, "provider_ref", ev.ProviderRef, "event_type", ev.Type)
		return s.repo.MarkPaymentEventError(ctx, eventRowID, "no matching purchase for provider_ref")
	}

	if ev.Status == payments.StatusFailed {
		if err := s.repo.MarkPurchaseFailed(ctx, p.ID); err != nil {
			return fmt.Errorf("mentoring.HandleWebhook: %w", err)
		}
		return s.repo.MarkPaymentEventProcessed(ctx, eventRowID)
	}

	if ev.AmountCents != p.AmountCents || !strings.EqualFold(ev.Currency, p.Currency) {
		slog.Error("mentoring: webhook amount/currency mismatch, purchase left pending",
			"purchase_id", p.ID, "expected_cents", p.AmountCents, "expected_currency", p.Currency,
			"got_cents", ev.AmountCents, "got_currency", ev.Currency)
		return s.repo.MarkPaymentEventError(ctx, eventRowID, "amount/currency mismatch")
	}

	if p.AppliedPPPPercent > 0 && p.Country != nil && ev.PayerCountry != "" && !strings.EqualFold(*p.Country, ev.PayerCountry) {
		return s.refundCountryMismatch(ctx, providerName, p, ev, eventRowID)
	}

	if _, _, err = s.confirmPurchase(ctx, p, ev.PaymentRef, eventRowID); err != nil {
		if errors.Is(err, ErrAlreadyPurchased) {
			slog.Error("mentoring: second paid purchase for an already-owned course, refund required",
				"purchase_id", p.ID, "user_id", p.UserID, "course_id", p.CourseID, "payment_ref", ev.PaymentRef)
			return s.repo.MarkPaymentEventError(ctx, eventRowID, "duplicate completed purchase for this user+course — refund required")
		}
		return s.failEvent(ctx, eventRowID, "confirm purchase failed: "+err.Error(), err)
	}
	return nil
}

func (s *Service) refundCountryMismatch(ctx context.Context, providerName string, p Purchase, ev payments.Event, eventRowID string) error {
	if p.Status == PurchaseStatusRefunded {
		return s.repo.MarkPaymentEventProcessed(ctx, eventRowID)
	}
	slog.Warn("mentoring: billing country differs from the regional-price country, refunding",
		"purchase_id", p.ID, "priced_for", *p.Country, "billing_country", ev.PayerCountry)
	if err := s.repo.MarkPurchaseCountryMismatch(ctx, p.ID, ev.PaymentRef, ppp.FailureCountryChange); err != nil {
		return s.failEvent(ctx, eventRowID, "mark country mismatch: "+err.Error(), err)
	}
	provider, err := s.providers.Get(providerName)
	if err != nil {
		return s.failEvent(ctx, eventRowID, "country mismatch refund: "+err.Error(), err)
	}
	if err := provider.Refund(ctx, ev.PaymentRef, ev.AmountCents); err != nil {
		return s.failEvent(ctx, eventRowID, "country mismatch refund: "+err.Error(), err)
	}
	p.Status = PurchaseStatusRefunding
	if err := s.revokePurchase(ctx, p, eventRowID); err != nil {
		return s.failEvent(ctx, eventRowID, "country mismatch revoke: "+err.Error(), err)
	}
	return nil
}

func (s *Service) failEvent(ctx context.Context, eventRowID, msg string, cause error) error {
	slog.Error("mentoring: payment event failed, awaiting retry", "event_row_id", eventRowID, "error", msg)
	if recErr := s.repo.RecordPaymentEventFailure(ctx, eventRowID, msg); recErr != nil {
		slog.Error("mentoring: could not record payment event failure", "event_row_id", eventRowID, "error", recErr)
	}
	return cause
}

func (s *Service) confirmPurchase(ctx context.Context, p Purchase, paymentRef, eventRowID string) (Purchase, bool, error) {
	var completed Purchase
	var transitioned bool
	err := s.repo.tx(ctx, func(tx pgx.Tx) error {
		var txErr error
		completed, transitioned, txErr = s.repo.MarkPurchaseCompletedTx(ctx, tx, p.ID, paymentRef)
		if txErr != nil {
			return txErr
		}
		if !transitioned {
			return nil
		}

		if p.CouponID != nil && completed.CouponID == nil {
			slog.Error("mentoring: recovered payment's coupon is held by another checkout, redemption not recorded",
				"purchase_id", completed.ID, "coupon_id", *p.CouponID)
		}
		if completed.CouponID != nil {
			if cErr := s.coupons.ConsumeTx(ctx, tx, *completed.CouponID, completed.UserID, completed.ID, completed.DiscountCents); cErr != nil {
				if errors.Is(cErr, coupons.ErrExhausted) || errors.Is(cErr, coupons.ErrUserLimit) {
					slog.Error("mentoring: coupon redemption lost race after payment captured, enrollment proceeds anyway",
						"purchase_id", completed.ID, "coupon_id", *completed.CouponID, "err", cErr)
				} else {
					return cErr
				}
			}
		}

		if s.billing != nil {
			if txErr := s.billing.CompletedTx(ctx, tx, completed.ID); txErr != nil {
				return txErr
			}
		}
		if completed.ProductType == billing.ProductGift {
			if eventRowID == "" {
				return nil
			}
			return s.repo.MarkPaymentEventProcessedTx(ctx, tx, eventRowID, completed.ID)
		}

		enrolledBy := completed.UserID
		_, txErr = s.coursesRepo.CreateEnrollmentTx(ctx, tx, courses.Enrollment{
			UserID: completed.UserID, CourseID: completed.CourseID, EnrolledBy: &enrolledBy,
		})

		if txErr != nil && !errors.Is(txErr, pgx.ErrNoRows) {
			return txErr
		}

		hasMentor, txErr := s.repo.HasActiveMentor(ctx, tx, completed.OrgID, completed.UserID)
		if txErr != nil {
			return txErr
		}
		if !hasMentor {
			purchaseID, courseID := completed.ID, completed.CourseID
			if _, txErr := s.tickets.CreateTx(ctx, tx, tickets.Ticket{
				OrgID: completed.OrgID, Kind: tickets.KindMentorship, RequesterID: completed.UserID,
				CourseID: &courseID, PurchaseID: &purchaseID,
			}); txErr != nil {
				return txErr
			}
		}

		if eventRowID != "" {
			if txErr := s.repo.MarkPaymentEventProcessedTx(ctx, tx, eventRowID, completed.ID); txErr != nil {
				return txErr
			}
		}
		return nil
	})
	if err != nil {
		return Purchase{}, false, err
	}
	return completed, transitioned, nil
}

const DefaultReconcileStaleAfter = 30 * time.Minute

func (s *Service) ReconcilePayments(ctx context.Context, staleAfter time.Duration) (int, error) {
	purchases, err := s.repo.ListStalePendingPurchases(ctx, staleAfter)
	if err != nil {
		return 0, fmt.Errorf("mentoring.ReconcilePayments: %w", err)
	}
	for _, p := range purchases {
		slog.ErrorContext(ctx, "payments reconcile: purchase pending past threshold",
			"purchase_id", p.ID, "provider", p.Provider, "provider_ref", p.ProviderRef, "purchased_at", p.PurchasedAt)
	}
	events, err := s.repo.ListStuckPaymentEvents(ctx, staleAfter)
	if err != nil {
		return 0, fmt.Errorf("mentoring.ReconcilePayments: %w", err)
	}
	for _, e := range events {
		slog.ErrorContext(ctx, "payments reconcile: payment event unprocessed past threshold",
			"event_row_id", e.ID, "provider", e.Provider, "event_id", e.EventID, "event_type", e.EventType,
			"payment_event_error", e.Error, "received_at", e.ReceivedAt)
	}
	return len(purchases) + len(events), nil
}
