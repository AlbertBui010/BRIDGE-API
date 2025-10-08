package worker

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/OpenBankingVN/BRIDGE-API/config"
	"github.com/OpenBankingVN/BRIDGE-API/internal/repo"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/client"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/ethereum"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/logger"
)

// Worker defines the interface for all workers
type Worker interface {
	Start(ctx context.Context) error
	Stop()
	IsRunning() bool
}

// WorkerStatus represents the status of a worker
type WorkerStatus struct {
	Name      string     `json:"name"`
	IsRunning bool       `json:"is_running"`
	StartedAt *time.Time `json:"started_at,omitempty"`
	StoppedAt *time.Time `json:"stopped_at,omitempty"`
	Error     string     `json:"error,omitempty"`
}

// Manager manages all bridge workers
type Manager struct {
	// Dependencies
	kafkaRepo    repo.KafkaRepo
	depositRepo  repo.DepositRepo
	withdrawRepo repo.WithdrawRepo
	walletRepo   repo.WalletLinkRepo
	bridgeRepo   repo.BridgeRepo
	obpClient    client.OBPClient
	bridgeClient *ethereum.BridgeClient
	logger       logger.Interface
	cfg          *config.Config

	// Workers
	depositWorker   *DepositWorker
	withdrawWorker  *WithdrawWorker
	reconcileWorker *ReconciliationWorker

	// Error handling
	errorHandler     *ErrorHandler
	circuitBreaker   *CircuitBreaker
	resilientWrapper *ResilientWorkerWrapper

	// Management
	workers           map[string]Worker
	workerStatus      map[string]*WorkerStatus
	mu                sync.RWMutex
	ctx               context.Context
	cancel            context.CancelFunc
	isRunning         bool
	healthCheckTicker *time.Ticker
}

// NewManager creates a new worker manager
func NewManager(
	kafkaRepo repo.KafkaRepo,
	depositRepo repo.DepositRepo,
	withdrawRepo repo.WithdrawRepo,
	walletRepo repo.WalletLinkRepo,
	bridgeRepo repo.BridgeRepo,
	obpClient client.OBPClient,
	bridgeClient *ethereum.BridgeClient,
	logger logger.Interface,
	cfg *config.Config,
) *Manager {
	ctx, cancel := context.WithCancel(context.Background())

	// Create error handling components
	retryConfig := DefaultRetryConfig()
	errorHandler := NewErrorHandler(kafkaRepo, logger, retryConfig, "bridge.dead-letter")
	circuitBreaker := NewCircuitBreaker(5, 30*time.Second, logger)
	resilientWrapper := NewResilientWorkerWrapper(errorHandler, circuitBreaker, logger)

	// Create workers
	depositWorker := NewDepositWorker(kafkaRepo, depositRepo, obpClient, logger, cfg)
	withdrawWorker := NewWithdrawWorker(kafkaRepo, withdrawRepo, walletRepo, obpClient, bridgeClient, logger, cfg)
	reconcileWorker := NewReconciliationWorker(bridgeRepo, depositRepo, withdrawRepo, walletRepo, obpClient, bridgeClient, logger, cfg)

	manager := &Manager{
		kafkaRepo:        kafkaRepo,
		depositRepo:      depositRepo,
		withdrawRepo:     withdrawRepo,
		walletRepo:       walletRepo,
		bridgeRepo:       bridgeRepo,
		obpClient:        obpClient,
		bridgeClient:     bridgeClient,
		logger:           logger,
		cfg:              cfg,
		depositWorker:    depositWorker,
		withdrawWorker:   withdrawWorker,
		reconcileWorker:  reconcileWorker,
		errorHandler:     errorHandler,
		circuitBreaker:   circuitBreaker,
		resilientWrapper: resilientWrapper,
		workers:          make(map[string]Worker),
		workerStatus:     make(map[string]*WorkerStatus),
		ctx:              ctx,
		cancel:           cancel,
	}

	// Register workers
	manager.registerWorker("deposit", depositWorker)
	manager.registerWorker("withdraw", withdrawWorker)
	manager.registerWorker("reconciliation", reconcileWorker)

	return manager
}

// registerWorker registers a worker with the manager
func (m *Manager) registerWorker(name string, worker Worker) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.workers[name] = worker
	m.workerStatus[name] = &WorkerStatus{
		Name:      name,
		IsRunning: false,
	}
}

// Start starts all registered workers
func (m *Manager) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.isRunning {
		return fmt.Errorf("worker manager is already running")
	}

	m.logger.Info("Starting Bridge Worker Manager")

	// Start all workers
	for name, worker := range m.workers {
		if err := m.startWorker(name, worker); err != nil {
			m.logger.Error(fmt.Sprintf("Failed to start worker %s: %v", name, err))
			// Continue starting other workers
		}
	}

	// Start health check monitoring
	m.startHealthCheck()

	m.isRunning = true
	m.logger.Info("Bridge Worker Manager started successfully")

	return nil
}

// startWorker starts an individual worker
func (m *Manager) startWorker(name string, worker Worker) error {
	m.logger.Info(fmt.Sprintf("Starting worker: %s", name))

	status := m.workerStatus[name]

	if err := worker.Start(m.ctx); err != nil {
		status.Error = err.Error()
		return fmt.Errorf("failed to start worker %s: %w", name, err)
	}

	now := time.Now()
	status.IsRunning = true
	status.StartedAt = &now
	status.Error = ""

	m.logger.Info(fmt.Sprintf("Worker %s started successfully", name))
	return nil
}

// Stop gracefully shuts down all workers
func (m *Manager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.isRunning {
		m.logger.Info("Worker manager is not running")
		return
	}

	m.logger.Info("Shutting down Bridge Worker Manager")

	// Stop health check
	if m.healthCheckTicker != nil {
		m.healthCheckTicker.Stop()
	}

	// Stop all workers
	for name, worker := range m.workers {
		m.stopWorker(name, worker)
	}

	// Cancel context
	m.cancel()

	m.isRunning = false
	m.logger.Info("Bridge Worker Manager shut down successfully")
}

// stopWorker stops an individual worker
func (m *Manager) stopWorker(name string, worker Worker) {
	m.logger.Info(fmt.Sprintf("Stopping worker: %s", name))

	status := m.workerStatus[name]

	worker.Stop()

	now := time.Now()
	status.IsRunning = false
	status.StoppedAt = &now

	m.logger.Info(fmt.Sprintf("Worker %s stopped", name))
}

// startHealthCheck starts periodic health checks for all workers
func (m *Manager) startHealthCheck() {
	m.healthCheckTicker = time.NewTicker(30 * time.Second)

	go func() {
		defer m.healthCheckTicker.Stop()

		for {
			select {
			case <-m.ctx.Done():
				return
			case <-m.healthCheckTicker.C:
				m.performHealthCheck()
			}
		}
	}()
}

// performHealthCheck checks the health of all workers
func (m *Manager) performHealthCheck() {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for name, worker := range m.workers {
		status := m.workerStatus[name]
		actuallyRunning := worker.IsRunning()

		if status.IsRunning != actuallyRunning {
			m.logger.Warn(fmt.Sprintf("Worker %s status mismatch: expected=%t, actual=%t",
				name, status.IsRunning, actuallyRunning))

			// Update status
			status.IsRunning = actuallyRunning
			if !actuallyRunning {
				now := time.Now()
				status.StoppedAt = &now
				status.Error = "Worker stopped unexpectedly"
			}
		}

		// Log health status
		if actuallyRunning {
			m.logger.Debug(fmt.Sprintf("Worker %s is healthy", name))
		} else {
			m.logger.Warn(fmt.Sprintf("Worker %s is not running", name))
		}
	}
}

// GetWorkerStatus returns the status of all workers
func (m *Manager) GetWorkerStatus() map[string]*WorkerStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Create a copy to avoid concurrent access issues
	statusCopy := make(map[string]*WorkerStatus)
	for name, status := range m.workerStatus {
		statusCopy[name] = &WorkerStatus{
			Name:      status.Name,
			IsRunning: status.IsRunning,
			StartedAt: status.StartedAt,
			StoppedAt: status.StoppedAt,
			Error:     status.Error,
		}
	}

	return statusCopy
}

// GetWorkerByName returns a specific worker by name
func (m *Manager) GetWorkerByName(name string) (Worker, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	worker, exists := m.workers[name]
	return worker, exists
}

// RestartWorker restarts a specific worker
func (m *Manager) RestartWorker(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	worker, exists := m.workers[name]
	if !exists {
		return fmt.Errorf("worker %s not found", name)
	}

	m.logger.Info(fmt.Sprintf("Restarting worker: %s", name))

	// Stop the worker
	m.stopWorker(name, worker)

	// Wait a moment for cleanup
	time.Sleep(1 * time.Second)

	// Start the worker again
	return m.startWorker(name, worker)
}

// IsRunning returns whether the manager is running
func (m *Manager) IsRunning() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.isRunning
}

// GetManagerStats returns statistics about the manager
func (m *Manager) GetManagerStats() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := map[string]interface{}{
		"is_running":            m.isRunning,
		"total_workers":         len(m.workers),
		"running_workers":       0,
		"stopped_workers":       0,
		"error_workers":         0,
		"circuit_breaker_state": m.circuitBreaker.GetState(),
	}

	for _, status := range m.workerStatus {
		if status.IsRunning {
			stats["running_workers"] = stats["running_workers"].(int) + 1
		} else {
			stats["stopped_workers"] = stats["stopped_workers"].(int) + 1
		}

		if status.Error != "" {
			stats["error_workers"] = stats["error_workers"].(int) + 1
		}
	}

	return stats
}

// EnableKafkaProducer enables Kafka producer for all workers
func (m *Manager) EnableKafkaProducer() {
	m.kafkaRepo.EnableProducer()
	m.logger.Info("Kafka producer enabled for all workers")
}

// DisableKafkaProducer disables Kafka producer for all workers
func (m *Manager) DisableKafkaProducer() {
	m.kafkaRepo.DisableProducer()
	m.logger.Info("Kafka producer disabled for all workers")
}

// EnableKafkaConsumer enables Kafka consumer for all workers
func (m *Manager) EnableKafkaConsumer() {
	m.kafkaRepo.EnableConsumer()
	m.logger.Info("Kafka consumer enabled for all workers")
}

// DisableKafkaConsumer disables Kafka consumer for all workers
func (m *Manager) DisableKafkaConsumer() {
	m.kafkaRepo.DisableConsumer()
	m.logger.Info("Kafka consumer disabled for all workers")
}
