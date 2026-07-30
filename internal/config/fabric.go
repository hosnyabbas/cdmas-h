package config

type FabricConfig struct {
        Enabled       bool   `yaml:"enabled"`
        Channel       string `yaml:"channel"`
        Chaincode     string `yaml:"chaincode"`

        MSPID         string `yaml:"mspID"`
        CryptoPath    string `yaml:"cryptoPath"`

        PeerEndpoint  string `yaml:"peerEndpoint"`
        GatewayPeer   string `yaml:"gatewayPeer"`

        CertPath      string `yaml:"certPath"`
        KeyPath       string `yaml:"keyPath"`
        TLSCertPath   string `yaml:"tlsCertPath"`
}