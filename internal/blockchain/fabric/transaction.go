package fabric

import (
	"github.com/hyperledger/fabric-gateway/pkg/client"
)

type FabricReceipt struct {
	TransactionID string

	Status string

	BlockNumber uint64

	Successful bool
}

func SubmitTransaction(
	contract *client.Contract,
	transactionName string,
	args ...string,
) (*FabricReceipt, error) {

	proposal, err := contract.NewProposal(
		transactionName,
		client.WithArguments(args...),
	)

	if err != nil {
		return nil, err
	}

	transaction, err := proposal.Endorse()

	if err != nil {
		return nil, err
	}

	commit, err := transaction.Submit()

	if err != nil {
		return nil, err
	}

	status, err := commit.Status()

	if err != nil {
		return nil, err
	}

	receipt := &FabricReceipt{

		TransactionID: commit.TransactionID(),

		Status: status.Code.String(),

		BlockNumber: status.BlockNumber,

		Successful: status.Successful,
	}

	return receipt, nil
}
