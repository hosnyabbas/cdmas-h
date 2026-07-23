package mission

import (
	"time"

	"github.com/google/uuid"
)

type Manager struct {
	missions map[string]*Mission
}

func NewManager() *Manager {

	return &Manager{
		missions: make(map[string]*Mission),
	}
}

func (m *Manager) CreateMission(
	description string,
	priority string,
) *Mission {

	mission := &Mission{

		ID: uuid.NewString(),

		Description: description,

		Priority: priority,

		Status: StatusCreated,

		CreatedAt: time.Now(),
	}

	m.missions[mission.ID] = mission

	return mission
}

func (m *Manager) CompleteMission(
	id string,
) {

	mission, ok := m.missions[id]

	if !ok {
		return
	}

	mission.Status = StatusCompleted

	mission.CompletedAt = time.Now()
}
