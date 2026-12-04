package main

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"os"
	"regexp"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/privacy"
	"github.com/nayanjaiswal1/kit/storage"
)

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func runErasureCmd(ctx context.Context, cmd string, pool *pgxpool.Pool, cfg *config.Config) (bool, error) {
	switch cmd {
	case "erased-ids":
		ids, err := privacy.NewRepo(pool, nil).ErasedUserIDs(ctx)
		if err != nil {
			return true, err
		}
		for _, id := range ids {
			fmt.Println(id)
		}
		return true, nil
	case "reerase":
		var ids []string
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() {
			line := sc.Text()
			if line == "" {
				continue
			}
			if !uuidRe.MatchString(line) {
				return true, fmt.Errorf("reerase: invalid user id %q", line)
			}
			ids = append(ids, line)
		}
		if err := sc.Err(); err != nil {
			return true, fmt.Errorf("reerase: read stdin: %w", err)
		}
		store, err := storage.NewMinioClient(cfg.Storage())
		if err != nil {
			return true, fmt.Errorf("reerase: storage: %w", err)
		}
		n, err := privacy.NewRepo(pool, store).ReErase(ctx, ids)
		slog.Info("reerase done", "requested", len(ids), "erased", n)
		return true, err
	}
	return false, nil
}
