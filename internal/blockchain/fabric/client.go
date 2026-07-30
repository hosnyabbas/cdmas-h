package fabric

import (
	"github.com/hyperledger/fabric-gateway/pkg/client"
)

type Client struct {
	Gateway *client.Gateway

	Network *client.Network

	Contract *client.Contract

	ChannelName string

	ChaincodeName string
}
