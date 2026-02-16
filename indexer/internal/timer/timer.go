package timer

import (
	"github.com/danila-kuryakin/snapshotBot/indexer/internal/config"
	"github.com/danila-kuryakin/snapshotBot/indexer/internal/indexer"
)

type ProposalTimerInterface interface {
	StartProposal()
	StartSpace(saveAllSpaces bool)
	StartVotes()
}

type Timer struct {
	ProposalTimerInterface
}

func NewTimer(index *indexer.Indexer, cfg *config.Config) *Timer {
	return &Timer{
		ProposalTimerInterface: NewProposalTimer(index, cfg),
	}
}
