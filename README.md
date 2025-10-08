# BRIDGE-API 🌉

A high-performance Go-based bridge system that enables seamless asset transfer between **Open Bank Project (OBP)** and **Ethereum blockchain**, facilitating secure crypto-fiat conversion for modern banking applications.

## 🎯 Project Objectives

The BRIDGE-API serves as a critical infrastructure component that:

- **Connects Traditional Banking with DeFi**: Bridge the gap between Open Bank Project's banking infrastructure and Ethereum's decentralized finance ecosystem
- **Enables Bi-directional Asset Transfer**: Allow users to convert fiat currency to crypto and vice versa through secure, automated processes
- **Maintains Regulatory Compliance**: Implement banking-grade security and compliance features required for financial institutions
- **Provides Real-time Settlement**: Process transactions with minimal latency while ensuring proper reconciliation between both systems

## 🏗️ System Architecture

```mermaid
graph TB
    subgraph "Traditional Banking"
        OBP[Open Bank Project]
        Bank[Bank System]
    end

    subgraph "Bridge Infrastructure"
        API[BRIDGE-API]
        DB[(PostgreSQL)]
        Queue[Kafka/Events]
    end

    subgraph "Blockchain"
        ETH[Ethereum Network]
        SC[Smart Contracts]
    end

    OBP <--> API
    Bank <--> API
    API <--> DB
    API <--> Queue
    API <--> ETH
    ETH <--> SC
```

## ✨ Key Features

### 🔗 Core Bridge Functionality

- **Wallet Linking**: Connect OBP user accounts with Ethereum addresses
- **Deposit Flow**: Fiat → Crypto conversion with automated processing
- **Withdrawal Flow**: Crypto → Fiat conversion with bank settlement
- **Balance Reconciliation**: Real-time balance synchronization between systems

### 🏦 Banking Integration

- **Open Banking API**: Full compatibility with OBP infrastructure
- **PSD2 Compliance**: European payment services directive support
- **Multi-Currency**: Support for various fiat currencies (VND, USD, EUR)
- **KYC/AML Integration**: Built-in compliance and verification workflows

### ⚡ Technical Excellence

- **Event-Driven Architecture**: Kafka-based async processing for scalability
- **Clean Architecture**: Domain-driven design following Go best practices
- **Enterprise Security**: JWT authentication, encryption, audit trails
- **High Availability**: Designed for 99.9% uptime with horizontal scaling

### 📊 Monitoring & Operations

- **Real-time Metrics**: Prometheus integration for monitoring
- **API Documentation**: Comprehensive Swagger/OpenAPI specs
- **Transaction Tracking**: Complete audit trail for all operations
- **Health Checks**: Automated system health monitoring

## 🚀 Quick Start

### Prerequisites

- Go 1.25+
- PostgreSQL 14+
- Docker & Docker Compose
- Ethereum testnet access (Sepolia)

### Installation

1. **Clone the repository**

```bash
git clone https://github.com/OpenBankingVN/BRIDGE-API.git
cd BRIDGE-API
```

2. **Start infrastructure services**

```bash
docker-compose up -d bridge-postgres
```

3. **Run database migrations**

```bash
PG_URL="postgres://bridge_user:bridge_password@localhost:5434/bridge_db" go run -tags migrate cmd/app/main.go
```

4. **Start the API server**

```bash
go run cmd/app/main.go
```

The API will be available at `http://localhost:10000`

### Configuration

Copy and configure the environment variables:

```bash
cp config/config.yaml config/config.local.yaml
# Edit config.local.yaml with your settings
```

Key configuration areas:

- **Database**: PostgreSQL connection settings
- **Ethereum**: RPC endpoints and contract addresses
- **OBP Integration**: Banking API credentials and endpoints
- **Security**: JWT secrets and encryption keys

## 📋 API Endpoints

### Bridge Operations

```
POST   /v1/bridge/link-wallet      # Link user wallet to ETH address
POST   /v1/bridge/unlink-wallet    # Unlink user wallet
GET    /v1/bridge/wallet/:user_id  # Get user wallet info
GET    /v1/bridge/deposits/:user_id # Get user deposit history
GET    /v1/bridge/withdrawals/:user_id # Get user withdrawal history
GET    /v1/bridge/stats            # Get bridge statistics
```

### User Management

```
POST   /v1/user                    # Create new user
GET    /v1/user/:id               # Get user details
POST   /v1/auth/login             # User authentication
```

### System Endpoints

```
GET    /healthz                   # Health check
GET    /metrics                   # Prometheus metrics
GET    /swagger/*any              # API documentation
```

## 🔄 Transaction Flows

### Deposit Flow (Fiat → Crypto)

1. User requests deposit address through OBP
2. User transfers fiat to designated bank account
3. Bridge detects transfer via banking API webhooks
4. Bridge mints equivalent crypto tokens on Ethereum
5. User receives crypto in their linked wallet

### Withdrawal Flow (Crypto → Fiat)

1. User initiates withdrawal request
2. Bridge validates crypto balance and compliance
3. Bridge burns crypto tokens on Ethereum
4. Bridge initiates fiat transfer via OBP API
5. User receives fiat in their bank account

## 🗄️ Database Schema

The system uses PostgreSQL with the following core tables:

- `users` - User account information
- `wallet_links` - Mapping between OBP users and ETH addresses
- `deposit_transactions` - Fiat to crypto conversion records
- `withdraw_transactions` - Crypto to fiat conversion records
- `bridge_transactions` - Reconciliation and audit records

## 🔧 Development

### Project Structure

```
├── cmd/app/                 # Application entry point
├── config/                  # Configuration management
├── internal/
│   ├── app/                # Application initialization
│   ├── controller/         # HTTP controllers
│   ├── entity/             # Domain entities
│   ├── repo/               # Repository interfaces & implementations
│   └── usecase/            # Business logic
├── migrations/             # Database migrations
├── pkg/                    # Shared packages
└── docs/                   # Documentation
```

### Running Tests

```bash
go test ./...
```

### Code Quality

```bash
# Format code
go fmt ./...

# Run linter
golangci-lint run

# Check for vulnerabilities
govulncheck ./...
```

## 🔒 Security Considerations

- **API Authentication**: JWT-based authentication with configurable expiry
- **Database Security**: Encrypted connections and parameter binding
- **Blockchain Security**: Private key management via HSM integration
- **Audit Logging**: Comprehensive logging of all financial operations
- **Rate Limiting**: Protection against API abuse and DDoS attacks

## 📊 Monitoring & Observability

The system provides comprehensive monitoring through:

- **Metrics**: Prometheus metrics for all critical operations
- **Logging**: Structured JSON logging with correlation IDs
- **Health Checks**: Kubernetes-ready health and readiness probes
- **Tracing**: Request tracing for debugging and performance analysis

## 🤝 Contributing

We welcome contributions! Please see our [Contributing Guidelines](CONTRIBUTING.md) for details.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Support

- **Documentation**: [API Docs](http://localhost:10000/swagger/index.html)
- **Issues**: [GitHub Issues](https://github.com/OpenBankingVN/BRIDGE-API/issues)
- **Discussions**: [GitHub Discussions](https://github.com/OpenBankingVN/BRIDGE-API/discussions)

## 🗺️ Roadmap

- [ ] Smart Contract Integration
- [ ] Multi-chain Support (Polygon, BSC)
- [ ] Advanced Analytics Dashboard
- [ ] Mobile SDK Development
- [ ] Institutional Trading Features
- [ ] Cross-border Payment Support

---

**Built with ❤️ for the future of finance**

# Bridge API

## Document Learning

- https://goethereumbook.org
