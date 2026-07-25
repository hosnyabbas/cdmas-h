package blockchain

import (
	"time"

	"github.com/google/uuid"
)

type Ledger struct {
	Transactions []Transaction
}

func NewLedger() *Ledger {

	return &Ledger{
		Transactions: make([]Transaction, 0),
	}
}

func (l *Ledger) Record(
	txType string,
	payload any,
) string {

	tx := Transaction{

		ID: uuid.NewString(),

		Type: txType,

		Timestamp: time.Now(),

		Payload: payload,

		Status: "APPROVED",
	}

	l.Transactions =
		append(
			l.Transactions,
			tx,
		)

	return tx.ID
}
