package repository

import (
	"context"

	"github.com/agentOS/services/agents/internal/models"
	"gorm.io/gorm"
)

// AgentsRepository defines the interface for agent data operations.
type AgentsRepository interface {
	CreateAgent(ctx context.Context, agent *models.Agent) error
	GetAgentByID(ctx context.Context, id string) (*models.Agent, error)
	UpdateAgent(ctx context.Context, agent *models.Agent) error
}

type postgresRepository struct {
	db *gorm.DB
}

// NewPostgresRepository creates a new instance of AgentsRepository.
func NewPostgresRepository(db *gorm.DB) AgentsRepository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) CreateAgent(ctx context.Context, agent *models.Agent) error {
	return r.db.WithContext(ctx).Create(agent).Error
}

func (r *postgresRepository) GetAgentByID(ctx context.Context, id string) (*models.Agent, error) {
	var agent models.Agent
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&agent).Error; err != nil {
		return nil, err
	}
	return &agent, nil
}

func (r *postgresRepository) UpdateAgent(ctx context.Context, agent *models.Agent) error {
	return r.db.WithContext(ctx).Save(agent).Error
}
