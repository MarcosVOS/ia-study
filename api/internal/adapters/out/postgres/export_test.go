package postgres

import (
	"context"

	"github.com/MarcosVOS/ia-study/api/internal/app"
)

// ExecInTx runs sql on the transaction behind tx, so tests can write rows the way a
// repository will.
func ExecInTx(ctx context.Context, tx app.Tx, sql string, args ...any) error {
	_, err := tx.(*txScope).tx.Exec(ctx, sql, args...)
	return err
}
