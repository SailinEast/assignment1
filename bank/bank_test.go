package bank

import (
	"math"
	"testing"
)

func TestBankAccount_Deposit(t *testing.T) {
	tests := []struct {
		name    string
		amount  float64
		wantErr bool
	}{
		{"valid deposit", 500, false},
		{"negative deposit", -500, true},
		{"zero deposit", 0, true},
		{"infinite deposit", math.Inf(0), true},
		{"nan deposit", math.NaN(), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ba := BankAccount{Balance: 100}

			balanceHad := ba.GetBalance()

			if err := ba.Deposit(tt.amount); (err != nil) != tt.wantErr {
				t.Errorf("Deposit(%f) error %v, wantErr: %v", tt.amount, err, tt.wantErr)
			}
			if !tt.wantErr && ba.GetBalance() != balanceHad+tt.amount {
				t.Errorf("got %v, want %v", ba.GetBalance(), balanceHad+tt.amount)
			}
			if !tt.wantErr && len(ba.Transactions) != 1 {
				t.Errorf("got %v, want 1", len(ba.Transactions))
			}
			if tt.wantErr && len(ba.Transactions) != 0 {
				t.Errorf("got %v, want 0", len(ba.Transactions))
			}
			if tt.wantErr && ba.GetBalance() != balanceHad {
				t.Errorf("got %v, want %v", ba.GetBalance(), balanceHad)
			}
		})
	}
}

func TestBankAccount_Withdraw(t *testing.T) {
	tests := []struct {
		name    string
		amount  float64
		wantErr bool
	}{
		{"valid withdraw", 300, false},
		{"exact withdraw", 500, false},
		{"negative withdraw", -500, true},
		{"zero withdraw", 0, true},
		{"over-withdraw", 600, true},
		{"infinite withdraw", math.Inf(0), true},
		{"nan withdraw", math.NaN(), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ba := BankAccount{Balance: 500}

			balanceHad := ba.GetBalance()

			if err := ba.Withdraw(tt.amount); (err != nil) != tt.wantErr {
				t.Errorf("Withdraw(%f) error = %v, wantErr = %v", tt.amount, err, tt.wantErr)
			}
			if !tt.wantErr && ba.GetBalance() != balanceHad-tt.amount {
				t.Errorf("got %v, want %v", ba.GetBalance(), balanceHad-tt.amount)
			}
			if !tt.wantErr && len(ba.Transactions) != 1 {
				t.Errorf("got %v, want 1", len(ba.Transactions))
			}
			if tt.wantErr && len(ba.Transactions) != 0 {
				t.Errorf("got %v, want 0", len(ba.Transactions))
			}
			if tt.wantErr && ba.GetBalance() != balanceHad {
				t.Errorf("got %v, want %v", ba.GetBalance(), balanceHad)
			}
		})
	}
}
