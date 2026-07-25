package intelligence

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/situation"
)

type Subscriber struct {
	Bus *events.Bus

	Service *OrganizationService
}

func NewSubscriber(
	bus *events.Bus,
	service *OrganizationService,
) *Subscriber {

	return &Subscriber{

		Bus: bus,

		Service: service,
	}
}

func (s *Subscriber) Start() {

	ch := s.Bus.Subscribe()

	go func() {

		for event := range ch {

			if event.Type != events.SituationCreated {

				continue
			}

			data, err :=
				json.Marshal(
					event.Payload,
				)

			if err != nil {

				continue
			}

			var payload events.SituationPayload

			err =
				json.Unmarshal(
					data,
					&payload,
				)

			if err != nil {

				fmt.Println(err)

				continue
			}

			sit :=
				&situation.Situation{

					ID: payload.SituationID,

					MissionID: payload.MissionID,

					Type: payload.Type,

					Description: payload.Description,

					Severity: payload.Severity,

					AffectedDomains: payload.AffectedDomains,
				}

			hierarchyResult,
				proposal,
				err :=
				s.Service.GenerateOrganization(
					sit,
				)

			if err != nil {

				fmt.Println(
					"OIE failed:",
					err,
				)

				continue
			}

			s.Bus.Publish(events.Event{

				ID: uuid.NewString(),

				Time: time.Now(),

				MissionID: payload.MissionID,

				Type: events.OrganizationGenerated,

				Source: "OrganizationIntelligenceEngine",

				Payload: events.OrganizationPayload{

					Coordinator: proposal.CoordinatorDomain,

					Domains: proposal.RequiredDomains,
				},
			})

			s.Bus.Publish(events.Event{

				ID: uuid.NewString(),

				Time: time.Now(),

				MissionID: payload.MissionID,

				Type: events.HierarchyCreated,

				Source: "OrganizationIntelligenceEngine",

				Payload: hierarchyResult,
			})

		}

	}()

}
