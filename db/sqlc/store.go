package db

import (
	"context"
	"database/sql"
	"fmt"
)

type Store struct {
	*Queries
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{
		Queries: New(db),
		db:      db,
	}
}

// to execute a function in a db transaction
func (s *Store) execTx(ctx context.Context, fn func(*Queries) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	err = fn(New(tx))
	if err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("tx err: %v rb err: %v", err, rbErr)
		}
		return err
	}

	return tx.Commit()
}

type TransferTxParams struct {
	FromAccount int64
	ToAccount   int64
	Amount      float64
}

type TransferTxResult struct {
	FromAccount     Account
	ToAccount       Account
	Transfer        Transfer
	ToTransaction   Transaction
	FromTransaction Transaction
}

// TransferTx performs a money transfer from one account to the other
// it creates a transfer record, add transactions and update accounts' balance
func (s *Store) TransferTx(ctx context.Context, args TransferTxParams) (TransferTxResult, error) {
	var result TransferTxResult
	err := s.execTx(ctx, func(q *Queries) error {
		var err error
		result.Transfer, err = q.CreateTransfer(ctx, CreateTransferParams(args))
		if err != nil {
			return err
		}

		result.FromTransaction, err = q.CreateTransaction(ctx, CreateTransactionParams{
			AccountID: args.FromAccount,
			Amount:    -args.Amount,
		})
		if err != nil {
			return err
		}

		result.ToTransaction, err = q.CreateTransaction(ctx, CreateTransactionParams{
			AccountID: args.ToAccount,
			Amount:    args.Amount,
		})
		if err != nil {
			return err
		}

		// Get account1 and update its balance
		account1, err := q.GetAccountForUpdate(ctx, args.FromAccount)
		if err != nil {
			return err
		}
		result.FromAccount, err = q.UpdateAccount(ctx, UpdateAccountParams{
			ID:       account1.ID,
			Owner:    account1.Owner,
			Currency: account1.Currency,
			Balance:  account1.Balance - args.Amount,
		})
		if err != nil {
			return err
		}

		// Get account2 and update its balance
		account2, err := q.GetAccountForUpdate(ctx, args.ToAccount)
		if err != nil {
			return err
		}
		result.ToAccount, err = q.UpdateAccount(ctx, UpdateAccountParams{
			ID:       account2.ID,
			Owner:    account2.Owner,
			Currency: account2.Currency,
			Balance:  account2.Balance + args.Amount,
		})
		if err != nil {
			return err
		}
		return nil
	})
	return result, err
}
