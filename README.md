# mineTorindger 🌍🚜

<p align="center">
  <img src="logo.svg" alt="mineTorindger Logo" width="150" height="150" />
</p>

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
- **Backend / API:** Golang + Fabric Gateway SDK (com roteamento via Gin REST)
- **Frontend / Dashboard:** Angular (com design system industrial estilo "diesel/petróleo", estatísticas de emissão em tempo real e visualização de transações no Ledger)

---

## 🚀 Como Instalar e Rodar o Projeto (Ambiente Local)

### Pré-requisitos
- **Docker** e **Docker Compose**
- Binários do **Hyperledger Fabric v2.5** (salvos em `~/hyperledger/fabric-samples/bin` e expostos no `$PATH`)
- **Go** (1.25 ou superior)
- **Node.js** (v20+ recomendado) e **npm**

### 1. Clonando o repositório e instalando dependências
```bash
git clone https://github.com/antonyguedes/mineTorindger.git
cd mineTorindger
npm install
```

### 2. Inicializando a Rede Fabric e Chaincode
Para inicializar o Orderer, Peer e instalar/comitar o smart contract de cálculo de emissões:
```bash
npm run fabric:rebuild
```

### 3. Rodando a API e o Frontend Angular
Para inicializar o servidor backend Go (porta `8080`) e o painel frontend Angular (porta `4200`) em paralelo com logs agregados:
```bash
npm run dev
```

Agora você pode acessar:
- **Painel ESG (Frontend):** [http://localhost:4200](http://localhost:4200)
- **API REST (Backend):** [http://localhost:8080/health](http://localhost:8080/health)

---

## ⚙️ Comandos do Projeto (npm scripts)

A raiz do projeto inclui facilitadores de automação:
- `npm run fabric:up` - Inicia os contêineres Docker da rede Fabric.
- `npm run fabric:deploy` - Compila e realiza o deploy do chaincode no canal `mychannel`.
- `npm run fabric:rebuild` - Limpa ambientes anteriores, inicializa a rede e instala o chaincode.
- `npm run fabric:down` - Desliga a rede e remove todos os volumes e certificados locais de testes.
- `npm run backend` - Compila e inicia o servidor Go REST.
- `npm run frontend` - Inicia o servidor de desenvolvimento do Angular.

---

## 🔮 Roadmap do Projeto

A infraestrutura básica da plataforma de auditoria foi totalmente concluída. Os próximos passos para produção envolvem:

- [x] **Desenvolvimento da REST API em Go (Gin):** Implementado e conectado via Fabric Gateway SDK.
- [x] **Integração Frontend em Angular:** Dashboard ESG com contagem de equipamentos, volume de emissões totais acumuladas e ledger visual.
- [x] **Agrupamento de Inicialização:** Centralização de scripts facilitadores no NPM.
- [ ] **Módulo de Ingestão de Dados Realistas:** Script em Python ou Go simulando o fluxo de envio contínuo de dados via webhooks do Cat MineStar.
- [ ] **Segurança e RBAC:** Autenticação OIDC/OAuth2 para restringir acesso de auditoria e cadastro de novos consumos.
- [ ] **Distribuição em Produção:** Implantação da infraestrutura em múltiplos hosts usando Kubernetes (K8s).
