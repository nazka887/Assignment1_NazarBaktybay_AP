package bank

import (
	"errors"
	"fmt"
)

const (
	DepositType  = "deposit"
	WithdrawType = "withdraw"
)

type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	Owner        string
	Balance      float64
	Transactions []Transaction
}

func (a *BankAccount) Deposit(amount float64) error {
	if !(amount > 0) {
		return errors.New("deposit amount must be positive")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{Type: DepositType, Amount: amount})
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if !(amount > 0) {
		return errors.New("withdrawal amount must be positive")
	}
	if amount > a.Balance {
		return errors.New("insufficient funds")
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{Type: WithdrawType, Amount: amount})
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) ProcessTransactions(transactions []Transaction) []error {
	var failed []error
	for i, t := range transactions {
		var err error
		switch t.Type {
		case DepositType:
			err = a.Deposit(t.Amount)
		case WithdrawType:
			err = a.Withdraw(t.Amount)
		default:
			err = fmt.Errorf("unknown transaction type %q", t.Type)
		}
		if err != nil {
			failed = append(failed, fmt.Errorf("transaction %d: %w", i+1, err))
		}
	}
	return failed
}
