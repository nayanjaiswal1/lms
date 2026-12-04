package coupons

func DiscountCents(c Coupon, amountCents int) int {
	if amountCents <= 0 {
		return 0
	}

	var discount int
	switch c.DiscountType {
	case DiscountTypePercent:

		discount = amountCents * c.DiscountValue / 100
	case DiscountTypeFixed:
		discount = c.DiscountValue
	}

	if discount < 0 {
		return 0
	}
	if discount > amountCents {
		discount = amountCents
	}

	if c.MaxDiscountCents != nil && discount > *c.MaxDiscountCents {
		discount = *c.MaxDiscountCents
	}
	return discount
}
