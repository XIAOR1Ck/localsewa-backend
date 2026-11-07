package service

import (
	"fmt"

	"github.com/XIAOR1Ck/localsewa-backend/internal/config"
	"github.com/XIAOR1Ck/localsewa-backend/internal/db"
)

type SVC struct {
	cfg             *config.Config
	repo            *db.Queries
	AuthService     *AuthService
	ProviderService *ProviderService
	MailService     *MailService
	// Add other services here
}

func InitServices(repo *db.Queries, cfg *config.Config) *SVC {
	mailClient, err := NewMailClient(cfg)
	if err != nil {
		fmt.Printf("Failed to initialize mail client \n %v", err)
	}
	return &SVC{
		repo:            repo,
		cfg:             cfg,
		AuthService:     NewAuthService(repo),
		ProviderService: NewProviderService(repo),
		MailService:     NewMailService(mailClient),
	}
}
