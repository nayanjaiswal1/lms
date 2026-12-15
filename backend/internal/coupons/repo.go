package coupons

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nayanjaiswal1/kit/pagination"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("coupons: begin tx: %w", err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("coupons.tx: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("coupons: commit tx: %w", err)
	}
	return nil
}

const couponColumns = `id, org_id, code, description, discount_type, discount_value,
	max_discount_cents, max_redemptions, redeemed_count, starts_at, expires_at,
	is_active, created_by, created_at, updated_at, min_purchase_cents, max_per_user`

func scanCoupon(row interface{ Scan(dest ...any) error }) (Coupon, error) {
	var c Coupon
	err := row.Scan(
		&c.ID, &c.OrgID, &c.Code, &c.Description, &c.DiscountType, &c.DiscountValue,
		&c.MaxDiscountCents, &c.MaxRedemptions, &c.RedeemedCount, &c.StartsAt, &c.ExpiresAt,
		&c.IsActive, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt, &c.MinPurchaseCents, &c.MaxPerUser,
	)
	return c, err
}

func (r *Repo) courseIDsFor(ctx context.Context, couponID string) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT course_id FROM coupon_courses WHERE coupon_id = $1`, couponID)
	if err != nil {
		return nil, fmt.Errorf("coupons: course ids: %w", err)
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("coupons: course ids: scan: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *Repo) courseIDsForMany(ctx context.Context, couponIDs []string) (map[string][]string, error) {
	out := make(map[string][]string, len(couponIDs))
	if len(couponIDs) == 0 {
		return out, nil
	}
	rows, err := r.pool.Query(ctx, `SELECT coupon_id, course_id FROM coupon_courses WHERE coupon_id = ANY($1)`, couponIDs)
	if err != nil {
		return nil, fmt.Errorf("coupons: course ids for many: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var couponID, courseID string
		if err := rows.Scan(&couponID, &courseID); err != nil {
			return nil, fmt.Errorf("coupons: course ids for many: scan: %w", err)
		}
		out[couponID] = append(out[couponID], courseID)
	}
	return out, rows.Err()
}

func setCourseIDsTx(ctx context.Context, tx pgx.Tx, orgID, couponID string, courseIDs []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM coupon_courses WHERE coupon_id = $1`, couponID); err != nil {
		return fmt.Errorf("coupons: clear course scope: %w", err)
	}
	if len(courseIDs) == 0 {
		return nil
	}

	var validCount int
	if err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM courses WHERE id = ANY($1) AND org_id = $2`, courseIDs, orgID,
	).Scan(&validCount); err != nil {
		return fmt.Errorf("coupons: verify course scope: %w", err)
	}
	if validCount != len(uniqueStrings(courseIDs)) {
		return fmt.Errorf("%w: one or more course_ids do not belong to this organization", ErrInvalid)
	}

	for _, courseID := range courseIDs {
		if _, err := tx.Exec(ctx,
			`INSERT INTO coupon_courses (coupon_id, course_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, couponID, courseID,
		); err != nil {
			return fmt.Errorf("coupons: set course scope: %w", err)
		}
	}
	return nil
}

func uniqueStrings(ss []string) []string {
	seen := make(map[string]struct{}, len(ss))
	out := make([]string, 0, len(ss))
	for _, s := range ss {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func (r *Repo) getByCode(ctx context.Context, orgID, code string) (Coupon, error) {
	c, err := scanCoupon(r.pool.QueryRow(ctx,
		`SELECT `+couponColumns+` FROM coupons WHERE org_id = $1 AND upper(code) = upper($2)`,
		orgID, code,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Coupon{}, ErrNotFound
		}
		return Coupon{}, fmt.Errorf("coupons: get by code: %w", err)
	}
	return c, nil
}

func (r *Repo) Validate(ctx context.Context, orgID, userID, courseID, code string, amountCents int) (Coupon, error) {
	c, err := r.getByCode(ctx, orgID, code)
	if err != nil {
		return Coupon{}, fmt.Errorf("coupons.Validate: %w", err)
	}
	if !c.IsActive {
		return Coupon{}, ErrInactive
	}

	var courseAllowed bool
	err = r.pool.QueryRow(ctx,
		`SELECT NOT EXISTS(SELECT 1 FROM coupon_courses WHERE coupon_id = $1)
		    OR EXISTS(SELECT 1 FROM coupon_courses WHERE coupon_id = $1 AND course_id = $2)`,
		c.ID, courseID,
	).Scan(&courseAllowed)
	if err != nil {
		return Coupon{}, fmt.Errorf("coupons: validate: check course scope: %w", err)
	}
	if !courseAllowed {
		return Coupon{}, ErrNotFound
	}

	if err := checkUsable(c, time.Now(), amountCents); err != nil {
		return Coupon{}, err
	}

	var used int
	err = r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM coupon_redemptions WHERE coupon_id = $1 AND user_id = $2`,
		c.ID, userID,
	).Scan(&used)
	if err != nil {
		return Coupon{}, fmt.Errorf("coupons: validate: count prior redemptions: %w", err)
	}
	if used >= c.MaxPerUser {
		return Coupon{}, ErrUserLimit
	}

	c.CourseIDs, err = r.courseIDsFor(ctx, c.ID)
	if err != nil {
		return Coupon{}, fmt.Errorf("coupons.Validate: %w", err)
	}
	return c, nil
}

func (r *Repo) ConsumeTx(ctx context.Context, tx pgx.Tx, couponID, userID, purchaseID string, discountCents int) error {
	var maxPerUser, used int
	err := tx.QueryRow(ctx,
		`SELECT c.max_per_user,
		        (SELECT COUNT(*) FROM coupon_redemptions r WHERE r.coupon_id = c.id AND r.user_id = $2)
		 FROM coupons c WHERE c.id = $1 FOR UPDATE OF c`,
		couponID, userID,
	).Scan(&maxPerUser, &used)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("coupons: consume: lock coupon: %w", err)
	}
	if used >= maxPerUser {
		return ErrUserLimit
	}

	tag, err := tx.Exec(ctx,
		`INSERT INTO coupon_redemptions (coupon_id, user_id, purchase_id, discount_cents) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (purchase_id) DO NOTHING`,
		couponID, userID, purchaseID, discountCents,
	)
	if err != nil {
		return fmt.Errorf("coupons: consume: insert redemption: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrUserLimit
	}

	var redeemedCount int
	err = tx.QueryRow(ctx,
		`UPDATE coupons SET redeemed_count = redeemed_count + 1, updated_at = now()
		 WHERE id = $1 AND is_active
		   AND (starts_at IS NULL OR starts_at <= now())
		   AND (expires_at IS NULL OR expires_at > now())
		   AND (max_redemptions IS NULL OR redeemed_count < max_redemptions)
		 RETURNING redeemed_count`,
		couponID,
	).Scan(&redeemedCount)
	if errors.Is(err, pgx.ErrNoRows) {
		if _, err := tx.Exec(ctx, `DELETE FROM coupon_redemptions WHERE purchase_id = $1`, purchaseID); err != nil {
			return fmt.Errorf("coupons: consume: drop unused redemption: %w", err)
		}
		return ErrExhausted
	}
	if err != nil {
		return fmt.Errorf("coupons: consume: update coupon: %w", err)
	}
	return nil
}

func ReleaseTx(ctx context.Context, tx pgx.Tx, purchaseID string) error {
	var couponID string
	err := tx.QueryRow(ctx,
		`DELETE FROM coupon_redemptions WHERE purchase_id = $1 RETURNING coupon_id`, purchaseID,
	).Scan(&couponID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("coupons: release: delete redemption: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE coupons SET redeemed_count = GREATEST(redeemed_count - 1, 0), updated_at = now() WHERE id = $1`, couponID,
	); err != nil {
		return fmt.Errorf("coupons: release: decrement count: %w", err)
	}
	return nil
}

func (r *Repo) Create(ctx context.Context, c Coupon, courseIDs []string) (Coupon, error) {
	var created Coupon
	err := r.tx(ctx, func(tx pgx.Tx) error {
		var txErr error
		created, txErr = scanCoupon(tx.QueryRow(ctx,
			`INSERT INTO coupons (org_id, code, description, discount_type, discount_value,
			   max_discount_cents, max_redemptions, starts_at, expires_at, created_by, min_purchase_cents, max_per_user)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
			 RETURNING `+couponColumns,
			c.OrgID, c.Code, c.Description, c.DiscountType, c.DiscountValue,
			c.MaxDiscountCents, c.MaxRedemptions, c.StartsAt, c.ExpiresAt, c.CreatedBy, c.MinPurchaseCents, c.MaxPerUser,
		))
		if txErr != nil {
			var pgErr *pgconn.PgError
			if errors.As(txErr, &pgErr) && pgErr.Code == "23505" {
				return fmt.Errorf("%w: a coupon with this code already exists", ErrInvalid)
			}
			return fmt.Errorf("coupons: create: %w", txErr)
		}
		return setCourseIDsTx(ctx, tx, c.OrgID, created.ID, courseIDs)
	})
	if err != nil {
		return Coupon{}, fmt.Errorf("coupons.Create: %w", err)
	}
	created.CourseIDs = courseIDs
	return created, nil
}

func (r *Repo) List(ctx context.Context, orgID string, includeInactive bool, p pagination.Params) (pagination.Page[Coupon], error) {
	args := []any{orgID}
	query := `SELECT ` + couponColumns + ` FROM coupons WHERE org_id = $1`
	if !includeInactive {
		query += ` AND is_active`
	}
	page, err := pagination.Query(ctx, r.pool, p, pagination.Keyset[Coupon]{
		Select:  query,
		Args:    args,
		TimeCol: "created_at",
		IDCol:   "id",
		Scan:    func(row pgx.Rows) (Coupon, error) { return scanCoupon(row) },
		Key:     func(c Coupon) (time.Time, string) { return c.CreatedAt, c.ID },
	})
	if err != nil {
		return pagination.Page[Coupon]{}, fmt.Errorf("coupons: list: %w", err)
	}
	ids := make([]string, len(page.Items))
	for i, c := range page.Items {
		ids[i] = c.ID
	}
	scopes, err := r.courseIDsForMany(ctx, ids)
	if err != nil {
		return pagination.Page[Coupon]{}, fmt.Errorf("coupons.List: %w", err)
	}
	for i := range page.Items {
		page.Items[i].CourseIDs = scopes[page.Items[i].ID]
	}
	return page, nil
}

func (r *Repo) Get(ctx context.Context, orgID, id string) (Coupon, error) {
	c, err := scanCoupon(r.pool.QueryRow(ctx,
		`SELECT `+couponColumns+` FROM coupons WHERE id = $1 AND org_id = $2`, id, orgID,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Coupon{}, ErrNotFound
		}
		return Coupon{}, fmt.Errorf("coupons: get: %w", err)
	}
	c.CourseIDs, err = r.courseIDsFor(ctx, c.ID)
	if err != nil {
		return Coupon{}, fmt.Errorf("coupons.Get: %w", err)
	}
	return c, nil
}

func (r *Repo) Update(ctx context.Context, orgID, id string, u CouponUpdate) (Coupon, error) {
	var updated Coupon
	err := r.tx(ctx, func(tx pgx.Tx) error {
		var txErr error
		updated, txErr = scanCoupon(tx.QueryRow(ctx,
			`UPDATE coupons SET description = $3, is_active = $4, expires_at = $5,
			   max_redemptions = $6, max_discount_cents = $7, min_purchase_cents = $8, max_per_user = $9, updated_at = now()
			 WHERE id = $1 AND org_id = $2
			 RETURNING `+couponColumns,
			id, orgID, u.Description, u.IsActive, u.ExpiresAt, u.MaxRedemptions, u.MaxDiscountCents, u.MinPurchaseCents, u.MaxPerUser,
		))
		if txErr != nil {
			if errors.Is(txErr, pgx.ErrNoRows) {
				return ErrNotFound
			}

			var pgErr *pgconn.PgError
			if errors.As(txErr, &pgErr) && pgErr.Code == "23514" {
				switch pgErr.ConstraintName {
				case "coupons_redeemed_count_check":
					return fmt.Errorf("%w: max_redemptions cannot be set below the current redeemed count", ErrInvalid)
				case "coupons_window_check":
					return fmt.Errorf("%w: expires_at must be after starts_at", ErrInvalid)
				default:
					return fmt.Errorf("%w: %s", ErrInvalid, pgErr.ConstraintName)
				}
			}
			return fmt.Errorf("coupons: update: %w", txErr)
		}
		return setCourseIDsTx(ctx, tx, orgID, updated.ID, u.CourseIDs)
	})
	if err != nil {
		if errors.Is(err, ErrNotFound) || errors.Is(err, ErrInvalid) {
			return Coupon{}, err
		}
		return Coupon{}, fmt.Errorf("coupons.Update: %w", err)
	}
	updated.CourseIDs = u.CourseIDs
	return updated, nil
}

func (r *Repo) Deactivate(ctx context.Context, orgID, id string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE coupons SET is_active = false, updated_at = now() WHERE id = $1 AND org_id = $2`, id, orgID,
	)
	if err != nil {
		return fmt.Errorf("coupons: deactivate: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
