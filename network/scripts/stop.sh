#!/bin/bash

# Volta para a raiz da pasta network
cd "$(dirname "$0")/.."

echo "=================================================="
echo "Derrubando os contêineres e limpando volumes..."
echo "=================================================="
docker compose down -v

echo "Limpando blocos e transações locais..."
rm -rf channel-artifacts
rm -rf crypto-config
rm -f mychannel.block

echo "=================================================="
echo "Rede limpa com sucesso!"
echo "=================================================="
