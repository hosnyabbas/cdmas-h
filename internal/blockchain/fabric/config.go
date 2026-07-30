package fabric

type Config struct {
	Network struct {
		MSPID        string `yaml:"mspID"`
		CryptoPath   string `yaml:"cryptoPath"`
		CertPath     string `yaml:"certPath"`
		KeyPath      string `yaml:"keyPath"`
		TLSCertPath  string `yaml:"tlsCertPath"`
		PeerEndpoint string `yaml:"peerEndpoint"`
		GatewayPeer  string `yaml:"gatewayPeer"`
	} `yaml:"network"`

	Channel struct {
		Name string `yaml:"name"`
	} `yaml:"channel"`

	Chaincode struct {
		Name string `yaml:"name"`
	} `yaml:"chaincode"`
}
