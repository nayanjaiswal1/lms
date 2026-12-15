package geo

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"

	kitmw "github.com/nayanjaiswal1/kit/middleware"
)

var (
	ErrNotAllowed     = errors.New("geo: country not in the allow list")
	ErrBlocked        = errors.New("geo: country in the block list")
	ErrUnknownCountry = errors.New("geo: country unknown")
	ErrInvalidCode    = errors.New("geo: invalid country code")
)

const iso3166Alpha2 = "" +
	"AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ " +
	"BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS BT BV BW BY BZ " +
	"CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ " +
	"DE DJ DK DM DO DZ " +
	"EC EE EG EH ER ES ET " +
	"FI FJ FK FM FO FR " +
	"GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY " +
	"HK HM HN HR HT HU " +
	"ID IE IL IM IN IO IQ IR IS IT " +
	"JE JM JO JP " +
	"KE KG KH KI KM KN KP KR KW KY KZ " +
	"LA LB LC LI LK LR LS LT LU LV LY " +
	"MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ " +
	"NA NC NE NF NG NI NL NO NP NR NU NZ " +
	"OM " +
	"PA PE PF PG PH PK PL PM PN PR PS PT PW PY " +
	"QA " +
	"RE RO RS RU RW " +
	"SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ " +
	"TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ " +
	"UA UG UM US UY UZ " +
	"VA VC VE VG VI VN VU " +
	"WF WS " +
	"YE YT " +
	"ZA ZM ZW"

var countries = func() map[string]struct{} {
	m := map[string]struct{}{}
	for _, c := range strings.Fields(iso3166Alpha2) {
		m[c] = struct{}{}
	}
	return m
}()

type Rules struct {
	Allowed []string `json:"allowed"`
	Blocked []string `json:"blocked"`
}

func Valid(code string) bool {
	_, ok := countries[code]
	return ok
}

func (r Rules) Empty() bool { return len(r.Allowed) == 0 && len(r.Blocked) == 0 }

func NormalizeRules(in Rules) (Rules, error) {
	out := Rules{Allowed: []string{}, Blocked: []string{}}
	seen := map[string]string{}
	add := func(list *[]string, kind string, codes []string) error {
		for _, raw := range codes {
			code := strings.ToUpper(strings.TrimSpace(raw))
			if !Valid(code) {
				return fmt.Errorf("%w: %q is not an ISO 3166-1 alpha-2 code", ErrInvalidCode, raw)
			}
			if prev, dup := seen[code]; dup {
				if prev != kind {
					return fmt.Errorf("%w: %s is in both the allowed and the blocked list", ErrInvalidCode, code)
				}
				continue
			}
			seen[code] = kind
			*list = append(*list, code)
		}
		return nil
	}
	if err := add(&out.Allowed, "allow", in.Allowed); err != nil {
		return Rules{}, err
	}
	if err := add(&out.Blocked, "block", in.Blocked); err != nil {
		return Rules{}, err
	}
	slices.Sort(out.Allowed)
	slices.Sort(out.Blocked)
	return out, nil
}

func Decide(r Rules, country string, unknownClosed bool) error {
	if r.Empty() {
		return nil
	}
	if country == "" {
		if unknownClosed {
			return ErrUnknownCountry
		}
		return nil
	}
	if len(r.Allowed) > 0 && !slices.Contains(r.Allowed, country) {
		return ErrNotAllowed
	}
	if slices.Contains(r.Blocked, country) {
		return ErrBlocked
	}
	return nil
}

type ctxKey struct{}

func Country(ctx context.Context) string {
	c, _ := ctx.Value(ctxKey{}).(string)
	return c
}

func WithCountry(ctx context.Context, country string) context.Context {
	return context.WithValue(ctx, ctxKey{}, country)
}

func parseCountry(v string) string {
	code := strings.ToUpper(strings.TrimSpace(v))
	if len(code) != 2 || code[0] < 'A' || code[0] > 'Z' || code[1] < 'A' || code[1] > 'Z' || code == "XX" {
		return ""
	}
	return code
}

func Middleware(header string, trustedCIDRs []string) (func(http.Handler) http.Handler, error) {
	header = strings.TrimSpace(header)
	trusted := make([]*net.IPNet, 0, len(trustedCIDRs))
	for _, c := range trustedCIDRs {
		_, n, err := net.ParseCIDR(strings.TrimSpace(c))
		if err != nil {
			return nil, fmt.Errorf("geo: trusted proxy CIDR %q: %w", c, err)
		}
		trusted = append(trusted, n)
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			country := ""
			if header != "" {
				if peer := net.ParseIP(kitmw.ClientIP(r)); peer != nil && slices.ContainsFunc(trusted, func(n *net.IPNet) bool { return n.Contains(peer) }) {
					country = parseCountry(r.Header.Get(header))
				}
			}
			next.ServeHTTP(w, r.WithContext(WithCountry(r.Context(), country)))
		})
	}, nil
}
