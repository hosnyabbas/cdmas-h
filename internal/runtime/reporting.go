package runtime

import (
	"time"

	"github.com/google/uuid"
)

func (a *Agent) CreateReport(
	taskID string,
	result string,
) Message {

	return Message{

		ID: uuid.NewString(),

		From: a.ID(),

		Type: ReportMessage,

		Payload: AgentReport{

			AgentID: a.ID(),

			TaskID: taskID,

			Status: string(a.State()),

			Result: result,
		},

		Time: time.Now(),
	}
}
