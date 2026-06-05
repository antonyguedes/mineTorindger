package fabric

import (
	"crypto/x509"
	"fmt"
	"os"
	"path"
	"time"

	"github.com/hyperledger/fabric-gateway/pkg/client"
	"github.com/hyperledger/fabric-gateway/pkg/identity"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

var (
	// Gateway is the active connection to the Fabric network
	Gateway *client.Gateway
	// Network is the target channel
	Network *client.Network
	// Contract is the target chaincode
	Contract *client.Contract
)

const (
	channelName   = "mychannel"
	chaincodeName = "minetorindger"
	mspID         = "Org1MSP"
	peerEndpoint  = "127.0.0.1:7051"
	gatewayPeer   = "peer0.org1.example.com"
)

// InitGateway establishes a gRPC connection to the Fabric Peer and initializes the Gateway SDK
func InitGateway(cryptoPath string) error {
	certPath := path.Join(cryptoPath, "peerOrganizations", "org1.example.com", "users", "User1@org1.example.com", "msp", "signcerts", "User1@org1.example.com-cert.pem")
	keyDir := path.Join(cryptoPath, "peerOrganizations", "org1.example.com", "users", "User1@org1.example.com", "msp", "keystore")
	tlsCertPath := path.Join(cryptoPath, "peerOrganizations", "org1.example.com", "peers", "peer0.org1.example.com", "tls", "ca.crt")

	// The gRPC client connection should be shared by all Gateway connections to this endpoint
	clientConnection, err := newGrpcConnection(tlsCertPath, peerEndpoint, gatewayPeer)
	if err != nil {
		return fmt.Errorf("failed to create gRPC connection: %w", err)
	}

	id, err := newIdentity(certPath, mspID)
	if err != nil {
		return fmt.Errorf("failed to load identity: %w", err)
	}

	sign, err := newSign(keyDir)
	if err != nil {
		return fmt.Errorf("failed to load private key: %w", err)
	}

	// Create a Gateway connection for a specific client identity
	Gateway, err = client.Connect(
		id,
		client.WithSign(sign),
		client.WithClientConnection(clientConnection),
		// Default timeouts for different gRPC calls
		client.WithEvaluateTimeout(5*time.Second),
		client.WithEndorseTimeout(15*time.Second),
		client.WithSubmitTimeout(5*time.Second),
		client.WithCommitStatusTimeout(1*time.Minute),
	)
	if err != nil {
		return fmt.Errorf("failed to connect to gateway: %w", err)
	}

	Network = Gateway.GetNetwork(channelName)
	Contract = Network.GetContract(chaincodeName)

	return nil
}

// newGrpcConnection creates a gRPC connection to the Gateway server.
func newGrpcConnection(tlsCertPath string, peerEndpoint string, gatewayPeer string) (*grpc.ClientConn, error) {
	certificate, err := loadCertificate(tlsCertPath)
	if err != nil {
		return nil, err
	}

	certPool := x509.NewCertPool()
	certPool.AddCert(certificate)
	transportCredentials := credentials.NewClientTLSFromCert(certPool, gatewayPeer)

	connection, err := grpc.Dial(peerEndpoint, grpc.WithTransportCredentials(transportCredentials))
	if err != nil {
		return nil, fmt.Errorf("failed to create gRPC connection: %w", err)
	}

	return connection, nil
}

// newIdentity creates a client identity for this Gateway connection using an X.509 certificate.
func newIdentity(certPath string, mspID string) (*identity.X509Identity, error) {
	certificate, err := loadCertificate(certPath)
	if err != nil {
		return nil, err
	}
	return identity.NewX509Identity(mspID, certificate)
}

// newSign creates a function that generates a digital signature from a message digest using a private key.
func newSign(keyDir string) (identity.Sign, error) {
	files, err := os.ReadDir(keyDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key directory: %w", err)
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("no private key found in %s", keyDir)
	}

	privateKeyPEM, err := os.ReadFile(path.Join(keyDir, files[0].Name()))
	if err != nil {
		return nil, fmt.Errorf("failed to read private key file: %w", err)
	}

	privateKey, err := identity.PrivateKeyFromPEM(privateKeyPEM)
	if err != nil {
		return nil, err
	}

	return identity.NewPrivateKeySign(privateKey)
}

func loadCertificate(filename string) (*x509.Certificate, error) {
	certificatePEM, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read certificate file: %w", err)
	}
	return identity.CertificateFromPEM(certificatePEM)
}
