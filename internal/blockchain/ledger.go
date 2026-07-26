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
	missionID string,
	actor string,
	action string,
	txType string,
	payload any,
) string {

	tx := Transaction{

		ID: uuid.NewString(),

		Type: txType,

		MissionID: missionID,

		Timestamp: time.Now(),

		Actor: actor,

		Action: action,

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

func (l *Ledger) QueryMission(
	missionID string,
) []Transaction {

	result :=
		[]Transaction{}

	for _, tx := range l.Transactions {

		if tx.MissionID == missionID {

			result =
				append(
					result,
					tx,
				)
		}
	}

	return result
}
