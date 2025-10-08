# BRIDGE-API High Level Architecture

## 🏗️ System Overview

```mermaid
graph TB
    subgraph "External Systems"
        OBP[Open Bank Project<br/>Banking APIs]
        ETH[Ethereum Network<br/>Sepolia Testnet]
        HSM[Vault/HSM<br/>Key Management]
    end

    subgraph "Bridge API System"
        subgraph "API Layer"
            REST[REST API Server<br/>Gin + JWT Auth<br/>Port: 10000]
            GRPC[gRPC Server<br/>Port: 9000]
            SWAGGER[Swagger UI<br/>API Documentation]
        end

        subgraph "Business Logic Layer"
            UC[Use Cases<br/>Business Logic]
            BRIDGE[Bridge Use Case<br/>Core Logic]
            USER[User Management]
            PAYMENT[Payment Processing]
        end

        subgraph "Data Access Layer"
            REPO[Repository Layer<br/>Contracts & Implementations]
            MODELS[Entity Models<br/>Domain Objects]
        end

        subgraph "Infrastructure Layer"
            subgraph "Storage"
                PG[(PostgreSQL<br/>Primary Database<br/>Port: 5434)]
                REDIS[(Redis<br/>Caching<br/>Port: 6379)]
            end

            subgraph "Message Queue"
                KAFKA[Kafka<br/>Event Streaming<br/>Port: 9092]
                RMQ[RabbitMQ<br/>RPC Queue<br/>Port: 5672]
                NATS[NATS<br/>Messaging<br/>Port: 4222]
            end

            subgraph "Blockchain Services"
                ETH_CLIENT[Ethereum Client<br/>Web3 Integration]
                POLLING[Block Polling<br/>Event Listener]
                ERC20[ERC20 Handler<br/>Token Operations]
            end
        end

        subgraph "Workers & Services"
            DEP_WORKER[Deposit Worker<br/>Process Fiat→Crypto]
            WITH_WORKER[Withdrawal Worker<br/>Process Crypto→Fiat]
            RECON_WORKER[Reconciliation Worker<br/>Balance Sync]
            AUDIT[Audit Service<br/>Transaction Logging]
        end

        subgraph "Monitoring & Ops"
            PROM[Prometheus<br/>Metrics]
            LOGS[Structured Logging<br/>Zerolog]
            HEALTH[Health Checks<br/>/healthz]
        end
    end

    %% External Connections
    OBP <--> REST
    ETH <--> ETH_CLIENT
    HSM <--> ETH_CLIENT

    %% Internal API Flow
    REST --> UC
    GRPC --> UC
    UC --> BRIDGE
    UC --> USER
    UC --> PAYMENT

    %% Data Flow
    BRIDGE --> REPO
    USER --> REPO
    PAYMENT --> REPO
    REPO --> MODELS
    REPO --> PG
    REPO --> REDIS

    %% Event Flow
    BRIDGE -.-> KAFKA
    KAFKA -.-> DEP_WORKER
    KAFKA -.-> WITH_WORKER
    KAFKA -.-> RECON_WORKER

    %% Blockchain Flow
    ETH_CLIENT --> POLLING
    POLLING --> ERC20
    ERC20 -.-> KAFKA

    %% RPC Flow
    REST -.-> RMQ
    GRPC -.-> NATS

    %% Monitoring
    REST --> PROM
    UC --> LOGS
    REPO --> AUDIT

    %% Styling
    classDef external fill:#e1f5fe
    classDef api fill:#f3e5f5
    classDef business fill:#e8f5e8
    classDef data fill:#fff3e0
    classDef infra fill:#fce4ec
    classDef worker fill:#f1f8e9
    classDef monitor fill:#e0f2f1

    class OBP,ETH,HSM external
    class REST,GRPC,SWAGGER api
    class UC,BRIDGE,USER,PAYMENT business
    class REPO,MODELS data
    class PG,REDIS,KAFKA,RMQ,NATS,ETH_CLIENT,POLLING,ERC20 infra
    class DEP_WORKER,WITH_WORKER,RECON_WORKER,AUDIT worker
    class PROM,LOGS,HEALTH monitor
```

## 🔄 Transaction Flow Architecture

### Deposit Flow (Fiat → Crypto)

```mermaid
sequenceDiagram
    participant User
    participant OBP as Open Bank Project
    participant API as Bridge API
    participant DB as PostgreSQL
    participant Kafka
    participant Worker as Deposit Worker
    participant ETH as Ethereum
    participant HSM as Vault/HSM

    User->>OBP: 1. Request deposit address
    OBP->>API: 2. POST /v1/bridge/deposits
    API->>DB: 3. Create deposit record
    API-->>OBP: 4. Return deposit details

    User->>OBP: 5. Transfer fiat to bank account
    OBP->>API: 6. Webhook: Fiat received
    API->>Kafka: 7. Publish deposit event

    Kafka->>Worker: 8. Consume deposit event
    Worker->>HSM: 9. Sign transaction
    Worker->>ETH: 10. Broadcast mint transaction
    ETH-->>Worker: 11. Transaction confirmed

    Worker->>DB: 12. Update deposit status
    Worker->>Kafka: 13. Publish completion event
    API->>OBP: 14. Notify completion
```

### Withdrawal Flow (Crypto → Fiat)

```mermaid
sequenceDiagram
    participant User
    participant API as Bridge API
    participant DB as PostgreSQL
    participant ETH as Ethereum
    participant Kafka
    participant Worker as Withdrawal Worker
    participant OBP as Open Bank Project
    participant HSM as Vault/HSM

    User->>API: 1. POST /v1/bridge/withdrawals
    API->>DB: 2. Validate user wallet
    API->>ETH: 3. Check crypto balance
    API->>DB: 4. Create withdrawal record
    API->>Kafka: 5. Publish withdrawal event

    Kafka->>Worker: 6. Consume withdrawal event
    Worker->>HSM: 7. Sign burn transaction
    Worker->>ETH: 8. Broadcast burn transaction
    ETH-->>Worker: 9. Transaction confirmed

    Worker->>OBP: 10. Initiate fiat transfer
    OBP-->>Worker: 11. Transfer confirmed
    Worker->>DB: 12. Update withdrawal status
    Worker->>Kafka: 13. Publish completion event
```

## 📊 Data Architecture

```mermaid
erDiagram
    USERS {
        string id PK
        string email
        string phone
        timestamp created_at
        timestamp updated_at
    }

    WALLET_LINKS {
        bigint id PK
        string user_id FK
        string eth_address
        boolean is_active
        timestamp created_at
        timestamp updated_at
    }

    DEPOSIT_TRANSACTIONS {
        bigint id PK
        string user_id FK
        string eth_address
        string tx_hash
        bigint block_number
        string amount
        string amount_eth
        string contract_address
        string status
        string obp_transaction_id
        timestamp processed_at
        timestamp created_at
        timestamp updated_at
    }

    WITHDRAW_TRANSACTIONS {
        bigint id PK
        string user_id FK
        string eth_address
        string request_id
        string amount
        string amount_eth
        string status
        string tx_hash
        bigint block_number
        string gas_price
        bigint gas_used
        string obp_transaction_id
        timestamp processed_at
        timestamp created_at
        timestamp updated_at
    }

    BRIDGE_TRANSACTIONS {
        bigint id PK
        string transaction_type
        bigint reference_id
        string eth_balance
        string obp_balance
        boolean is_reconciled
        string reconcile_error
        timestamp created_at
    }

    USERS ||--o{ WALLET_LINKS : has
    USERS ||--o{ DEPOSIT_TRANSACTIONS : makes
    USERS ||--o{ WITHDRAW_TRANSACTIONS : makes
    DEPOSIT_TRANSACTIONS ||--o| BRIDGE_TRANSACTIONS : reconciles
    WITHDRAW_TRANSACTIONS ||--o| BRIDGE_TRANSACTIONS : reconciles
```

## 🔧 Technology Stack

### Core Technologies

- **Language**: Go 1.25
- **Web Framework**: Gin (REST), gRPC
- **Database**: PostgreSQL with GORM ORM
- **Caching**: Redis
- **Message Queue**: Kafka, RabbitMQ, NATS
- **Blockchain**: Ethereum (go-ethereum client)

### Infrastructure

- **Authentication**: JWT tokens
- **Documentation**: Swagger/OpenAPI
- **Monitoring**: Prometheus metrics
- **Logging**: Zerolog structured logging
- **Key Management**: Vault/HSM integration
- **Container**: Docker support

### Development Tools

- **Migration**: golang-migrate
- **Code Quality**: golangci-lint, gofumpt
- **Security**: govulncheck
- **Mocking**: gomock

## 🚀 Deployment Architecture

```mermaid
graph TB
    subgraph "Load Balancer"
        LB[Nginx/HAProxy<br/>SSL Termination]
    end

    subgraph "API Cluster"
        API1[Bridge API Instance 1<br/>Port: 10000]
        API2[Bridge API Instance 2<br/>Port: 10000]
        API3[Bridge API Instance 3<br/>Port: 10000]
    end

    subgraph "Worker Cluster"
        W1[Deposit Worker]
        W2[Withdrawal Worker]
        W3[Reconciliation Worker]
    end

    subgraph "Data Layer"
        PG_PRIMARY[(PostgreSQL Primary)]
        PG_REPLICA[(PostgreSQL Replica)]
        REDIS_CLUSTER[(Redis Cluster)]
    end

    subgraph "Message Queue Cluster"
        KAFKA_CLUSTER[Kafka Cluster<br/>3 Brokers]
    end

    subgraph "Monitoring Stack"
        PROMETHEUS[Prometheus]
        GRAFANA[Grafana]
        ALERT[AlertManager]
    end

    LB --> API1
    LB --> API2
    LB --> API3

    API1 --> PG_PRIMARY
    API2 --> PG_PRIMARY
    API3 --> PG_PRIMARY

    API1 --> REDIS_CLUSTER
    API2 --> REDIS_CLUSTER
    API3 --> REDIS_CLUSTER

    API1 --> KAFKA_CLUSTER
    API2 --> KAFKA_CLUSTER
    API3 --> KAFKA_CLUSTER

    KAFKA_CLUSTER --> W1
    KAFKA_CLUSTER --> W2
    KAFKA_CLUSTER --> W3

    W1 --> PG_PRIMARY
    W2 --> PG_PRIMARY
    W3 --> PG_PRIMARY

    PG_PRIMARY --> PG_REPLICA

    API1 --> PROMETHEUS
    API2 --> PROMETHEUS
    API3 --> PROMETHEUS

    PROMETHEUS --> GRAFANA
    PROMETHEUS --> ALERT
```

## 🔐 Security Architecture

### Authentication & Authorization

- **JWT Tokens**: Stateless authentication
- **API Keys**: Service-to-service authentication
- **mTLS**: Secure communication with OBP
- **Role-based Access**: User permission management

### Blockchain Security

- **HSM Integration**: Hardware security modules for key storage
- **Multi-sig Wallets**: Multiple signature requirements
- **Transaction Signing**: Secure transaction creation
- **Private Key Management**: Never store keys in application

### Data Security

- **Encryption at Rest**: Database encryption
- **Encryption in Transit**: TLS 1.3 for all communications
- **Audit Logging**: Complete transaction audit trail
- **Rate Limiting**: API abuse protection

## 📈 Scalability Considerations

### Horizontal Scaling

- **Stateless API Design**: Easy to scale API instances
- **Worker Pools**: Scale processing workers independently
- **Database Sharding**: Partition data by user/region
- **Caching Strategy**: Redis for frequently accessed data

### Performance Optimization

- **Connection Pooling**: Database connection management
- **Async Processing**: Event-driven architecture with Kafka
- **Batch Processing**: Bulk operations where possible
- **Monitoring**: Real-time performance metrics

## 🔍 Monitoring & Observability

### Metrics Collection

- **Business Metrics**: Transaction volumes, success rates
- **Technical Metrics**: Response times, error rates
- **Infrastructure Metrics**: CPU, memory, disk usage
- **Blockchain Metrics**: Gas prices, confirmation times

### Logging Strategy

- **Structured Logging**: JSON format with correlation IDs
- **Log Levels**: Debug, Info, Warn, Error, Fatal
- **Centralized Logging**: ELK stack or similar
- **Audit Trail**: Complete transaction history

### Health Checks

- **Liveness Probes**: API server health
- **Readiness Probes**: Dependencies availability
- **Deep Health Checks**: Database, Redis, Kafka connectivity
- **Blockchain Health**: Ethereum node connectivity
