package fabric

import (
	"crypto"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"github.com/hyperledger/fabric-gateway/pkg/client"
	"github.com/hyperledger/fabric-gateway/pkg/identity"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"os"
	"path/filepath"

	cdconfig "github.com/hosnyabbas/cdmas-h/internal/config"
)

func Connect(
	cfg *cdconfig.FabricConfig,
) (*Client, error) {

	tlsCertPath := filepath.Join(
		cfg.CryptoPath,
		cfg.TLSCertPath,
	)

	tlsCert, err := os.ReadFile(tlsCertPath)
	if err != nil {
		return nil, err
	}

	certPool := x509.NewCertPool()

	certBlock, _ := pem.Decode(tlsCert)

	cert, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		return nil, err
	}

	certPool.AddCert(cert)

	transportCredentials := credentials.NewTLS(
		&tls.Config{
			RootCAs: certPool,
		},
	)

	conn, err := grpc.Dial(
		cfg.PeerEndpoint,
		grpc.WithTransportCredentials(
			transportCredentials,
		),
	)

	if err != nil {
		return nil, err
	}

	certificate, err := loadCertificate(cfg)

	if err != nil {
		return nil, err
	}

	id, err := identity.NewX509Identity(
		cfg.MSPID,
		certificate,
	)

	if err != nil {
		return nil, err
	}

	privateKey, err := loadPrivateKey(cfg)

	if err != nil {
		return nil, err
	}

	sign, err := identity.NewPrivateKeySign(privateKey)

	if err != nil {
		return nil, err
	}

	gateway, err := client.Connect(
		id,
		client.WithSign(sign),
		client.WithClientConnection(conn),
	)

	if err != nil {
		return nil, err
	}

	network := gateway.GetNetwork(
		cfg.Channel,
	)

	contract := network.GetContract(
		cfg.Chaincode,
	)

	return &Client{

		Gateway: gateway,

		Network: network,

		Contract: contract,

		ChannelName: cfg.Channel,

		ChaincodeName: cfg.Chaincode,
	}, nil

}

func loadCertificate(
	cfg *cdconfig.FabricConfig,
) (*x509.Certificate, error) {

	path := filepath.Join(
		cfg.CryptoPath,
		cfg.CertPath,
	)

	data, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(data)

	return x509.ParseCertificate(block.Bytes)

}

func loadPrivateKey(
	cfg *cdconfig.FabricConfig,
) (crypto.PrivateKey, error) {

	files, err := os.ReadDir(
		filepath.Join(
			cfg.CryptoPath,
			cfg.KeyPath,
		),
	)

	if err != nil {
		return nil, err
	}

	keyBytes, err := os.ReadFile(
		filepath.Join(
			cfg.CryptoPath,
			cfg.KeyPath,
			files[0].Name(),
		),
	)

	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(keyBytes)

	key, err := x509.ParsePKCS8PrivateKey(
		block.Bytes,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"private key parse error: %v",
			err,
		)
	}

	return key, nil
}
