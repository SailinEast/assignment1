package bank

import (
	"errors"
	"fmt"
	"math"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func (ba *BankAccount) Deposit(amount float64) error {
	if amount <= 0 || math.IsInf(amount, 0) || math.IsNaN(amount) {
		return errors.New("deposit amount must be greater than 0")
	}
	ba.Balance += amount
	ba.Transactions = append(ba.Transactions, fmt.Sprintf("Deposit: %.2f", amount))
	return nil
}

func (ba *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 || math.IsInf(amount, 0) || math.IsNaN(amount) {
		return errors.New("withdraw amount must be greater than 0")
	}
	if amount > ba.Balance {
		return errors.New("insufficient funds")
	}
	ba.Balance -= amount
	ba.Transactions = append(ba.Transactions, fmt.Sprintf("Withdraw: %.2f", amount))
	return nil
}

func (ba *BankAccount) GetBalance() float64 {
	return ba.Balance
}
