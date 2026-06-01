#!/bin/bash
set -e

# Define os caminhos dos binários do Fabric
BIN_DIR="$HOME/hyperledger/fabric-samples/bin"
export PATH=${BIN_DIR}:${PATH}

# Diretório raiz da rede
NETWORK_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$NETWORK_DIR"

echo "=================================================="
echo "Limpando artefatos antigos..."
echo "=================================================="
./scripts/stop.sh 2>/dev/null || true
rm -rf crypto-config channel-artifacts
mkdir channel-artifacts

echo "=================================================="
echo "1. Gerando certificados (cryptogen)..."
echo "=================================================="
export FABRIC_CFG_PATH="$NETWORK_DIR"
cryptogen generate --config=./crypto-config.yaml --output="crypto-config"

echo "=================================================="
echo "2. Gerando Bloco do Canal da Aplicação..."
echo "=================================================="
configtxgen -profile OneOrgApplicationGenesis -outputBlock ./channel-artifacts/mychannel.block -channelID mychannel

echo "=================================================="
echo "3. Subindo os contêineres Docker..."
echo "=================================================="
# Removi a CLI do docker-compose, pois executaremos direto do host usando os binários locais (como no green-trace)
docker compose up -d

echo "Aguardando 5s para o Orderer subir..."
sleep 5

echo "=================================================="
echo "4. Juntando o Orderer ao Canal (via osnadmin)..."
echo "=================================================="
CRYPTO="$NETWORK_DIR/crypto-config"
ORDERER_CA="$CRYPTO/ordererOrganizations/example.com/tlsca/tlsca.example.com-cert.pem"
ORDERER_CERT="$CRYPTO/ordererOrganizations/example.com/orderers/orderer.example.com/tls/server.crt"
ORDERER_KEY="$CRYPTO/ordererOrganizations/example.com/orderers/orderer.example.com/tls/server.key"

osnadmin channel join \
  --channelID mychannel \
  --config-block "$NETWORK_DIR/channel-artifacts/mychannel.block" \
  --orderer-address localhost:7053 \
  --ca-file "$ORDERER_CA" \
  --client-cert "$ORDERER_CERT" \
  --client-key "$ORDERER_KEY"

sleep 3

echo "=================================================="
echo "5. Juntando o Peer ao Canal..."
echo "=================================================="
export FABRIC_CFG_PATH="$NETWORK_DIR"

CORE_PEER_LOCALMSPID="Org1MSP" \
CORE_PEER_ADDRESS="localhost:7051" \
CORE_PEER_TLS_ENABLED=true \
CORE_PEER_TLS_ROOTCERT_FILE="$CRYPTO/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt" \
CORE_PEER_MSPCONFIGPATH="$CRYPTO/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp" \
peer channel join \
  -b "$NETWORK_DIR/channel-artifacts/mychannel.block" \
  --orderer localhost:7050 \
  --tls --cafile "$ORDERER_CA"

echo "=================================================="
echo "Rede Customizada Simples rodando com sucesso!"
echo "=================================================="
