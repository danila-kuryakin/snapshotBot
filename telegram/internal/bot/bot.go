package bot

import (
	"github.com/danila-kuryakin/snapshotBot/telegram/internal/config"
	"github.com/danila-kuryakin/snapshotBot/telegram/internal/service"
)

type DaoBotInterface interface {
	StartBot()
}

type Bot struct {
	DaoBotInterface
}

func NewBot(service *service.Service, cfg *config.Config) *Bot {
	return &Bot{
		DaoBotInterface: NewDaoBot(service, cfg),
	}
}
