package tenant

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
)

const (
	setting = "app.org_id"
	noOrg   = "00000000-0000-0000-0000-000000000000"
)

type orgKey struct{}

func WithOrg(ctx context.Context, orgID string) context.Context {
	if orgID == "" {
		orgID = noOrg
	}
	return context.WithValue(ctx, orgKey{}, orgID)
}

func AllOrgs(ctx context.Context) context.Context {
	return context.WithValue(ctx, orgKey{}, "")
}

func AllOrgsHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(AllOrgs(r.Context())))
	})
}

func BindConn(ctx context.Context, conn *pgx.Conn) (bool, error) {
	orgID, _ := ctx.Value(orgKey{}).(string)
	data := conn.PgConn().CustomData()
	if current, _ := data[setting].(string); current == orgID {
		return true, nil
	}
	if _, err := conn.Exec(ctx, `SELECT set_config($1, $2, false)`, setting, orgID); err != nil {
		return false, fmt.Errorf("tenant: bind connection: %w", err)
	}
	data[setting] = orgID
	return true, nil
}
