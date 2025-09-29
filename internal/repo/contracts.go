// Package repo implements application outer layer logic. Each logic group in own file.
package repo

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/OpenBankingVN/BRIDGE-API/internal/entity"
	"github.com/OpenBankingVN/BRIDGE-API/internal/repo/persistent/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:generate mockgen -source=contracts.go -destination=../usecase/mocks_repo_test.go -package=usecase_test

type (
	// TranslationRepo -.
	TranslationRepo interface {
		Store(context.Context, models.TranslationModel) error
		GetHistory(context.Context) ([]entity.Translation, error)
	}

	// TranslationWebAPI -.
	TranslationWebAPI interface {
		Translate(entity.Translation) (entity.Translation, error)
	}

	// UserRepo -.
	UserRepo interface {
		Create(context.Context, models.UserModel) (entity.User, error)
		GetByID(context.Context, string) (entity.User, error)
		GetByEmail(context.Context, string) (entity.User, error)
		Update(context.Context, models.UserModel) error
		Delete(context.Context, string) error
		List(context.Context) ([]entity.User, error)
		// Database access methods
		GetBuilder() squirrel.StatementBuilderType
		GetPool() *pgxpool.Pool
	}

	// RedisRepo -.
	RedisRepo interface {
		SetValue(context.Context, entity.RedisValue) error
		GetValue(context.Context, string) (entity.RedisValue, error)
	}

	// KafkaRepo -.
	KafkaRepo interface {
		SendMessage(ctx context.Context, topic string, key []byte, value interface{}) error
		AddConsumer(topic, groupID string, handler func(ctx context.Context, key, value []byte) error) error
		StartConsumer(ctx context.Context, topic string) error
		StartAllConsumers(ctx context.Context)
		Close() error

		// Control methods
		EnableProducer()
		DisableProducer()
		IsProducerEnabled() bool
		EnableConsumer()
		DisableConsumer()
		IsConsumerEnabled() bool
		GetStatus() map[string]interface{}
	}

	// NatsRepo -.
	NatsRepo interface {
		Publish(subject string, data []byte) error
		Subscribe(subject string, handler func(msg []byte)) (unsubscribe func() error, err error)
	}

	// WalletLinkRepo - Bridge system wallet linking repository
	WalletLinkRepo interface {
		Create(context.Context, models.WalletLinkModel) (entity.WalletLink, error)
		GetByUserID(context.Context, string) (entity.WalletLink, error)
		GetByEthAddress(context.Context, string) (entity.WalletLink, error)
		GetByID(context.Context, int64) (entity.WalletLink, error)
		Update(context.Context, models.WalletLinkModel) error
		Delete(context.Context, int64) error
		List(context.Context) ([]entity.WalletLink, error)
		Deactivate(context.Context, int64) error
	}

	// DepositRepo - Bridge system deposit repository
	DepositRepo interface {
		Create(context.Context, models.DepositTransactionModel) (entity.DepositTransaction, error)
		GetByID(context.Context, int64) (entity.DepositTransaction, error)
		GetByTxHash(context.Context, string) (entity.DepositTransaction, error)
		GetByUserID(context.Context, string) ([]entity.DepositTransaction, error)
		GetByStatus(context.Context, entity.DepositStatus) ([]entity.DepositTransaction, error)
		UpdateStatus(context.Context, int64, entity.DepositStatus) error
		UpdateProcessing(context.Context, int64, string, *string) error      // id, obpTransactionID, errorMessage
		List(context.Context, int, int) ([]entity.DepositTransaction, error) // offset, limit
		GetPendingDeposits(context.Context) ([]entity.DepositTransaction, error)
	}

	// WithdrawRepo - Bridge system withdrawal repository
	WithdrawRepo interface {
		Create(context.Context, models.WithdrawTransactionModel) (entity.WithdrawTransaction, error)
		GetByID(context.Context, int64) (entity.WithdrawTransaction, error)
		GetByRequestID(context.Context, string) (entity.WithdrawTransaction, error)
		GetByTxHash(context.Context, string) (entity.WithdrawTransaction, error)
		GetByUserID(context.Context, string) ([]entity.WithdrawTransaction, error)
		GetByStatus(context.Context, entity.WithdrawStatus) ([]entity.WithdrawTransaction, error)
		UpdateStatus(context.Context, int64, entity.WithdrawStatus) error
		UpdateTxHash(context.Context, int64, string, int64, string, int64) error // id, txHash, blockNumber, gasPrice, gasUsed
		UpdateProcessing(context.Context, int64, string, *string) error          // id, obpTransactionID, errorMessage
		List(context.Context, int, int) ([]entity.WithdrawTransaction, error)    // offset, limit
		GetPendingWithdrawals(context.Context) ([]entity.WithdrawTransaction, error)
	}

	// BridgeRepo - Bridge system reconciliation repository
	BridgeRepo interface {
		Create(context.Context, models.BridgeTransactionModel) (entity.BridgeTransaction, error)
		GetByID(context.Context, int64) (entity.BridgeTransaction, error)
		GetByReferenceID(context.Context, string, int64) (entity.BridgeTransaction, error) // transactionType, referenceID
		GetUnreconciled(context.Context) ([]entity.BridgeTransaction, error)
		UpdateReconciliation(context.Context, int64, bool, *string) error   // id, isReconciled, error
		List(context.Context, int, int) ([]entity.BridgeTransaction, error) // offset, limit
		GetBalanceSummary(context.Context) (map[string]string, error)       // returns ETH and OBP balances
	}
)
