package fabric

import (
	"github.com/hyperledger/fabric-gateway/pkg/client"
)

type Client struct {
	// Gateway objects
	Gateway  *client.Gateway
	Network  *client.Network
	Contract *client.Contract

	// Network metadata
	ChannelName   string
	ChaincodeName string
}

// Close releases the underlying Fabric Gateway connection.
func (c *Client) Close() error {
	if c == nil || c.Gateway == nil {
		return nil
	}

	return c.Gateway.Close()
}