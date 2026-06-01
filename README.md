# mineTorindger 🌍🚜

Uma camada de confiança e auditoria ambiental baseada em DLT (Distributed Ledger Technology) para frotas pesadas de mineração, atuando como um complemento independente ao sistema **Cat MineStar**.

## 📖 O Problema

O sistema Cat MineStar gerencia com excelência a telemetria e o consumo de combustível de frotas pesadas na mineração mundial. Contudo, ele armazena esses dados em bancos de dados tradicionais e centralizados. Em um cenário global onde investidores, governos e órgãos reguladores exigem relatórios ESG (Environmental, Social, and Governance) rigorosos, dados centralizados são vulneráveis a:
- Erros de digitação
- Manipulações sistêmicas
- Exclusões acidentais ou propositais
- *Greenwashing* (fraude ambiental)

Isso torna os processos de auditoria ambiental lentos, caros e complexos, minando a credibilidade das metas de descarbonização corporativa.

## 💡 A Solução

**mineTorindger** é uma plataforma independente e agnóstica baseada em Hyperledger Fabric. Ela atua consumindo os dados brutos de queima de combustível em tempo real do Cat MineStar e os registrando em uma Blockchain corporativa totalmente privada. 

A rede calcula de forma **imutável e automática** as emissões de carbono utilizando o padrão **GHG Protocol** (Fator Diesel de 2.68 kgCO2e por Litro). Uma vez registrado no Ledger, o dado jamais poderá ser alterado, apagado ou fraudado, oferecendo um portal de transparência instantânea para auditores e investidores.

## 🛠️ Tecnologias Utilizadas

- **Smart Contracts (Chaincode):** Golang
- **Blockchain / DLT:** Hyperledger Fabric v2.5 LTS (Rede Customizada Minimalista com consenso Raft e TLS)
- **Backend / API (Em breve):** Golang + Fabric Gateway SDK
- **Frontend / Dashboard (Em breve):** Angular 

---

## 🚀 Como Instalar e Rodar o Projeto (Ambiente Local)

### Pré-requisitos
- **Docker** e **Docker Compose**
- Binários do **Hyperledger Fabric v2.5** (salvos em `~/hyperledger/fabric-samples/bin` e expostos no `$PATH`)
- **Go** (1.19 ou superior)

### 1. Clonando o repositório
```bash
git clone https://github.com/SEU-USUARIO/mineTorindger.git
cd mineTorindger
```

### 2. Subindo a Infraestrutura da Rede (Fabric)
A rede é composta por 1 Orderer e 1 Peer (`Org1`). 
Para limpar o ambiente de testes anteriores e iniciar a rede com seus certificados TLS e blocos genesis:
```bash
./network/scripts/start.sh
```

### 3. Realizando o Deploy do Chaincode
O Chaincode em Go (localizado na pasta `/chaincode`) empacota a lógica de cálculo de emissão de CO2. Para compilar, aprovar e instalar o contrato na rede:
```bash
./network/scripts/deploy_chaincode.sh
```

### 4. Testando o Smart Contract via CLI
Se tudo ocorreu bem, você pode simular o consumo de um caminhão utilizando os binários do `peer` via terminal. 

**Registrando 100.5 Litros consumidos pelo Caminhão TRUCK_01:**
```bash
export PATH=$HOME/hyperledger/fabric-samples/bin:$PATH
export FABRIC_CFG_PATH="$PWD/network"
export CORE_PEER_TLS_ENABLED=true
export CORE_PEER_LOCALMSPID="Org1MSP"
export CORE_PEER_TLS_ROOTCERT_FILE="$PWD/network/crypto-config/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt"
export CORE_PEER_MSPCONFIGPATH="$PWD/network/crypto-config/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp"
export CORE_PEER_ADDRESS="localhost:7051"
ORDERER_CA="$PWD/network/crypto-config/ordererOrganizations/example.com/tlsca/tlsca.example.com-cert.pem"

peer chaincode invoke -o localhost:7050 --ordererTLSHostnameOverride orderer.example.com --tls --cafile "$ORDERER_CA" -C mychannel -n minetorindger --peerAddresses localhost:7051 --tlsRootCertFiles "$CORE_PEER_TLS_ROOTCERT_FILE" -c '{"function":"RecordConsumption","Args":["REC_001", "TRUCK_01", "2023-10-27T10:00:00Z", "100.5"]}' --waitForEvent
```

**Consultando o Ledger para validar a conversão do GHG Protocol:**
```bash
peer chaincode query -C mychannel -n minetorindger -c '{"function":"GetAllRecords","Args":[]}'
```
*A resposta esperada conterá a emissão calculada imutável (269.34 kgCO2e).*

---

## 🛑 Como Desligar a Rede
Para parar os contêineres e manter o banco de dados/volumes (pause):
```bash
docker compose -f network/docker-compose.yaml down
```

Para **destruir** a rede, limpar os certificados gerados e excluir todos os volumes do docker:
```bash
./network/scripts/stop.sh
```

---

## 🔮 Próximos Passos (Roadmap)

A arquitetura base de Blockchain já está consolidada. O desenvolvimento continuará com:

- [ ] **Desenvolvimento da REST API em Go (Gin/Fiber):** Criar os endpoints HTTP para interagir com o Hyperledger Fabric via Gateway SDK, facilitando a ingestão de dados que virá do Cat MineStar.
- [ ] **Integração Frontend em Angular:** Construção de um painel de administração (Dashboard) ESG com gráficos de emissão, histórico imutável por equipamento e logs de auditoria visual.
- [ ] **Módulo de Ingestão de Dados (Mock):** Script em Go/Python para simular chamadas de Webhooks disparadas pelo MineStar enviando a telemetria do combustível em tempo real.
