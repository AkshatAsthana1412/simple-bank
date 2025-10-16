package db

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand"
	"os"
	"testing"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

var testQueries *Queries
var testDB *sql.DB

func TestMain(m *testing.M) {
	var err error

	// Connect to test database
	testDB, err = sql.Open("postgres", "postgresql://root:secret@localhost:5432/simple_bank?sslmode=disable")
	if err != nil {
		fmt.Printf("Cannot connect to database: %v\n", err)
		os.Exit(1)
	}

	// Create queries instance
	testQueries = New(testDB)

	// Run tests
	code := m.Run()

	// Cleanup
	testDB.Close()

	os.Exit(code)
}

// createRandomAccount creates a random account for testing
func createRandomAccount(t *testing.T) Account {
	arg := CreateAccountParams{
		Owner:    fmt.Sprintf("owner_%d", rand.Int63()),
		Balance:  float64(rand.Intn(10000)),
		Currency: "USD",
	}

	account, err := testQueries.CreateAccount(context.Background(), arg)
	require.NoError(t, err)
	require.NotEmpty(t, account)

	require.Equal(t, arg.Owner, account.Owner)
	require.Equal(t, arg.Balance, account.Balance)
	require.Equal(t, arg.Currency, account.Currency)
	require.NotZero(t, account.ID)
	require.NotZero(t, account.CreatedAt)

	return account
}

func TestTransferTx(t *testing.T) {
	// Create test accounts
	account1 := createRandomAccount(t)
	account2 := createRandomAccount(t)

	// Create store instance
	store := NewStore(testDB)

	// Number of concurrent transfers
	n := 5
	amount := float64(20)

	// Channels for collecting results and errors
	results := make(chan TransferTxResult, n)
	errs := make(chan error, n)

	fmt.Println(">> before: ", account1.Balance, account2.Balance)
	// Run concurrent transfers
	for i := 0; i < n; i++ {
		go func() {
			ctx := context.Background()
			fromAccount := account1.ID
			toAccount := account2.ID

			result, err := store.TransferTx(ctx, TransferTxParams{
				FromAccount: fromAccount,
				ToAccount:   toAccount,
				Amount:      amount,
			})

			errs <- err
			results <- result
		}()
	}

	// Collect results
	existed := make(map[int64]bool)
	for i := 0; i < n; i++ {
		err := <-errs
		require.NoError(t, err, "Transfer should not have an error")

		result := <-results

		// Validate Transfer object
		require.NotEmpty(t, result.Transfer, "Transfer object should not be empty")
		require.NotZero(t, result.Transfer.ID, "Transfer ID should not be zero")
		require.NotZero(t, result.Transfer.CreatedAt, "Transfer CreatedAt should not be zero")
		require.Equal(t, amount, result.Transfer.Amount, "Transfer Amount should equal %v", amount)

		// Verify transfer is unique
		require.NotContains(t, existed, result.Transfer.ID, "Transfer ID should be unique")
		existed[result.Transfer.ID] = true

		// Validate FromTransaction
		require.NotEmpty(t, result.FromTransaction, "FromTransaction object should not be empty")
		require.NotZero(t, result.FromTransaction.CreatedAt, "FromTransaction CreatedAt should not be zero")
		require.Equal(t, -amount, result.FromTransaction.Amount, "FromTransaction Amount should be negative %v", -amount)

		// Validate ToTransaction
		require.NotEmpty(t, result.ToTransaction, "ToTransaction object should not be empty")
		require.NotZero(t, result.ToTransaction.CreatedAt, "ToTransaction CreatedAt should not be zero")
		require.Equal(t, amount, result.ToTransaction.Amount, "ToTransaction Amount should equal %v", amount)

		// Verify transaction accounts match transfer accounts
		require.Equal(t, result.Transfer.FromAccount, result.FromTransaction.AccountID,
			"FromTransaction AccountID should match Transfer FromAccount")
		require.Equal(t, result.Transfer.ToAccount, result.ToTransaction.AccountID,
			"ToTransaction AccountID should match Transfer ToAccount")

		// Verify transfer was persisted in database
		_, err = testQueries.GetTransfer(context.Background(), result.Transfer.ID)
		require.NoError(t, err, "Transfer should be retrievable from database")

		// validate accounts
		fromAccount := result.FromAccount
		toAccount := result.ToAccount
		require.NotEmpty(t, fromAccount)
		require.NotEmpty(t, toAccount)
		require.Equal(t, fromAccount.ID, account1.ID)
		require.Equal(t, toAccount.ID, account2.ID)

		fmt.Println(">> tx: ", fromAccount.Balance, toAccount.Balance)
		// validate account balances
		diff1 := account1.Balance - fromAccount.Balance
		diff2 := toAccount.Balance - account2.Balance
		require.Equal(t, diff1, diff2)
		require.Equal(t, int(diff1)%int(amount), 0)
	}

}

// TestTransferTxSingle tests a single transfer transaction
func TestTransferTxSingle(t *testing.T) {
	// Create test accounts
	account1 := createRandomAccount(t)
	account2 := createRandomAccount(t)

	// Create store instance
	store := NewStore(testDB)

	// Transfer amount
	amount := float64(20)

	// Execute transfer
	result, err := store.TransferTx(context.Background(), TransferTxParams{
		FromAccount: account1.ID,
		ToAccount:   account2.ID,
		Amount:      amount,
	})

	// Validate no error
	require.NoError(t, err, "Transfer should not have an error")

	// Validate Transfer object
	require.NotEmpty(t, result.Transfer, "Transfer object should not be empty")
	require.NotZero(t, result.Transfer.ID, "Transfer ID should not be zero")
	require.NotZero(t, result.Transfer.CreatedAt, "Transfer CreatedAt should not be zero")
	require.Equal(t, account1.ID, result.Transfer.FromAccount, "Transfer FromAccount should match")
	require.Equal(t, account2.ID, result.Transfer.ToAccount, "Transfer ToAccount should match")
	require.Equal(t, amount, result.Transfer.Amount, "Transfer Amount should equal %v", amount)

	// Validate FromTransaction
	require.NotEmpty(t, result.FromTransaction, "FromTransaction object should not be empty")
	require.NotZero(t, result.FromTransaction.CreatedAt, "FromTransaction CreatedAt should not be zero")
	require.Equal(t, account1.ID, result.FromTransaction.AccountID, "FromTransaction AccountID should match")
	require.Equal(t, -amount, result.FromTransaction.Amount, "FromTransaction Amount should be negative %v", -amount)

	// Validate ToTransaction
	require.NotEmpty(t, result.ToTransaction, "ToTransaction object should not be empty")
	require.NotZero(t, result.ToTransaction.CreatedAt, "ToTransaction CreatedAt should not be zero")
	require.Equal(t, account2.ID, result.ToTransaction.AccountID, "ToTransaction AccountID should match")
	require.Equal(t, amount, result.ToTransaction.Amount, "ToTransaction Amount should equal %v", amount)

	// Verify transaction accounts match transfer accounts
	require.Equal(t, result.Transfer.FromAccount, result.FromTransaction.AccountID,
		"FromTransaction AccountID should match Transfer FromAccount")
	require.Equal(t, result.Transfer.ToAccount, result.ToTransaction.AccountID,
		"ToTransaction AccountID should match Transfer ToAccount")

	// Verify transfer was persisted in database
	_, err = testQueries.GetTransfer(context.Background(), result.Transfer.ID)
	require.NoError(t, err, "Transfer should be retrievable from database")
}
