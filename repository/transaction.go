package repository

import (
	"context"

	"gorm.io/gorm"
)

// transaction model
type transactionContextKey struct{}

// WithTx adds a GORM transaction to the context
func WithTx(ctx context.Context, tx *gorm.DB) context.Context {
	return context.WithValue(ctx, transactionContextKey{}, tx)
}

// DBFromContext returns the transaction if one exists
func DBFromContext(ctx context.Context, database *gorm.DB) *gorm.DB {
	tx, ok := ctx.Value(transactionContextKey{}).(*gorm.DB)
	if ok && tx != nil {
		return tx.WithContext(ctx)
	}

	return database.WithContext(ctx)
}
