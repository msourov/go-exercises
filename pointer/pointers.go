package main

import "fmt"

type BankAccount struct {
	Balance float64
}

func Deposit(account *BankAccount, amount float64) {
	account.Balance += amount
}

func pointers() {
	ba := BankAccount{Balance: 100.00}
	Deposit(&ba, 10.5)
	Deposit(&ba, 20.5)
	fmt.Println("Bank balance after deposit", ba.Balance)
}
