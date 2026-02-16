package models

import (
	"database/sql"
)

type NewData struct {
	TableName string   `json:"table_name"`
	IDs       []string `json:"ids"`
}

type ProposalEvent struct {
	ID      string `db:"hex_id"`  // Уникальный идентификатор пропозиции
	Created int64  `db:"created"` // Время создания записи
	Start   int64  `db:"start"`   // Время начала голосования
	End     int64  `db:"end"`     // Время окончание голосования
}

type SpaceEvent struct {
	ID      string       `db:"space_id"` // Уникальный идентификатор пропозиции
	Created sql.NullTime `db:"created"`  // Время создания записи
}

type CurrentEvent struct {
	ID        string       `db:"hex_id"`
	EventType string       `db:"event_type"`
	EventTime sql.NullTime `db:"event_at"`
	EventID   string       `db:"event_id"`
	EventName string       `db:"event_name"`
	Title     string       `db:"title"`
}

type CurrentProposalEvent struct {
	Users        []int64      `json:"user_id"`
	CurrentEvent CurrentEvent `json:"current_event"`
}

type CurrentSpaceEvent struct {
	Users        []int64      `json:"user_id"`
	CurrentEvent CurrentEvent `json:"current_event"`
}
