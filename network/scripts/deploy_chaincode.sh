#!/bin/bash
set -e

# Define caminhos
BIN_DIR="$HOME/hyperledger/fabric-samples/bin"
export PATH=${BIN_DIR}:${PATH}

NETWORK_DIR="$(cd "$(dirname "$0")/.." && pwd)"
CHAINCODE_DIR="$(cd "$NETWORK_DIR/../chaincode" && pwd)"
cd "$NETWORK_DIR"

CRYPTO="$NETWORK_DIR/crypto-config"
ORDERER_CA="$CRYPTO/ordererOrganizations/example.com/tlsca/tlsca.example.com-cert.pem"

# Variáveis do Peer Administrativo
export FABRIC_CFG_PATH="$NETWORK_DIR"
export CORE_PEER_TLS_ENABLED=true
export CORE_PEER_LOCALMSPID="Org1MSP"
export CORE_PEER_TLS_ROOTCERT_FILE="$CRYPTO/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt"
export CORE_PEER_MSPCONFIGPATH="$CRYPTO/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp"
export CORE_PEER_ADDRESS="localhost:7051"

CC_NAME="minetorindger"
CC_VERSION="1.0"
CC_SEQUENCE=1

echo "=================================================="
echo "1. Empacotando o Chaincode em Go (vendor)..."
echo "=================================================="
pushd "$CHAINCODE_DIR"
go mod vendor
popd

peer lifecycle chaincode package minetorindger.tar.gz \
  --path "$CHAINCODE_DIR" \
  --lang golang \
  --label ${CC_NAME}_${CC_VERSION}

echo "=================================================="
echo "2. Instalando o Chaincode no Peer..."
echo "=================================================="
peer lifecycle chaincode install minetorindger.tar.gz

echo "=================================================="
echo "3. Capturando o Package ID..."
echo "=================================================="
PACKAGE_ID=$(peer lifecycle chaincode queryinstalled | grep "Package ID: ${CC_NAME}_${CC_VERSION}" | sed -n 's/^Package ID: //; s/, Label:.*$//p')
echo "Package ID: $PACKAGE_ID"

echo "=================================================="
echo "4. Aprovando a definição do Chaincode..."
echo "=================================================="
peer lifecycle chaincode approveformyorg \
  -o localhost:7050 \
  --ordererTLSHostnameOverride orderer.example.com \
  --tls --cafile "$ORDERER_CA" \
  --channelID mychannel \
  --name $CC_NAME \
  --version $CC_VERSION \
  --package-id $PACKAGE_ID \
  --sequence $CC_SEQUENCE \
  --waitForEvent

echo "=================================================="
echo "5. Executando o Commit do Chaincode no canal..."
echo "=================================================="
peer lifecycle chaincode commit \
  -o localhost:7050 \
  --ordererTLSHostnameOverride orderer.example.com \
  --tls --cafile "$ORDERER_CA" \
  --channelID mychannel \
  --name $CC_NAME \
  --version $CC_VERSION \
  --sequence $CC_SEQUENCE \
  --peerAddresses localhost:7051 \
  --tlsRootCertFiles "$CORE_PEER_TLS_ROOTCERT_FILE" \
  --waitForEvent

echo "=================================================="
echo "6. Inicializando Ledger (InitLedger)..."
echo "=================================================="
sleep 2 # Aguarda o container do chaincode instanciar
peer chaincode invoke \
  -o localhost:7050 \
  --ordererTLSHostnameOverride orderer.example.com \
  --tls --cafile "$ORDERER_CA" \
  -C mychannel \
  -n $CC_NAME \
  --peerAddresses localhost:7051 \
  --tlsRootCertFiles "$CORE_PEER_TLS_ROOTCERT_FILE" \
  -c '{"function":"InitLedger","Args":[]}' \
  --waitForEvent

echo "=================================================="
echo "Deploy completo do Chaincode no canal 'mychannel'!"
echo "=================================================="
