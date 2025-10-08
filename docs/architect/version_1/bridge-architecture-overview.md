# Bridge API Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        BRIDGE API ARCHITECTURE                          │
└─────────────────────────────────────────────────────────────────────────┘

┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Blockchain    │───▶│ Event Listener  │───▶│  Kafka Topics   │
│ (Smart Contract)│    │  (Monitoring)   │    │ (Event Stream)  │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                                        │
                                    ┌───────────────────┼────────────────────┐
                                    │                   ▼                    │
                        ┌─────────────────────────────────────────────────┐  │
                        │            WORKER MANAGER                       │  │
                        │          (Central Control)                      │  │
                        └─────────────────────────────────────────────────┘  │
                                    │                   │                    │
                   ┌────────────────┼─────────────────  │ ───────────────────┼────┐
                   │                ▼                   ▼                    ▼    │
          ┌─────────────────┐ ┌─────────────────┐ ┌─────────────────┐ ┌───────────│
          │ Deposit Worker  │ │Withdraw Worker  │ │Reconcile Worker │ │Error Hand.│
          │ • Blockchain→OBP│ │ • OBP→Blockchain│ │ • Balance Check │ │• Retry    │
          │ • Validation    │ │ • Debit Account │ │ • Discrepancies │ │• DLQ      │
          │ • Credit Account│ │ • Send ETH      │ │ • Alerts        │ │• Circuit  │
          └─────────────────┘ └─────────────────┘ └─────────────────┘ └───────────│
                   │                   │                   │                      │
                   └────────────────   │ ───────────────   │ ─────────────────────┘
                                       ▼                   ▼
                        ┌─────────────────┐    ┌─────────────────┐
                        │ PostgreSQL DB   │    │  OBP Banking    │
                        │• Transactions   │    │• Account Mgmt   │
                        │• Reconciliation │    │• Balance Ops    │
                        │• Audit Trail    │    │• User Validation│
                        └─────────────────┘    └─────────────────┘
```
