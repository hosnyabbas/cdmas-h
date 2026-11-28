package reorganization

import (
	"fmt"
	"time"

	"github.com/hosny/CDHMAS/internal/blockchain"
	"github.com/hosny/CDHMAS/internal/config"
	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/hierarchy"
	"github.com/hosny/CDHMAS/internal/llm"
	"github.com/hosny/CDHMAS/internal/metrics"
	"github.com/hosny/CDHMAS/internal/policy"
	"github.com/hosny/CDHMAS/internal/simulation"
	"github.com/hosny/CDHMAS/internal/validator"
)

type Service struct {
	Client llm.Client

	FeedbackGenerator FeedbackGenerator

	Campaign string

	TREEnabled bool

	Hierarchy *hierarchy.Hierarchy

	DomainRegistry *config.DomainRegistry

	AgentRegistry *config.AgentRegistry

	Policies *policy.Policies

	PolicyEngine *policy.Engine

	Governance blockchain.Governance

	EventBus *events.Bus

	MissionID string
}

const MaxReorganizationRetries = 3

func (s *Service) publishRejection(missionID, reason string) error {
	if err := s.EventBus.Publish(
		events.NewEvent(
			events.ReorganizationRejected,
			missionID,
			"TRE",
			reason,
		),
	); err != nil {
		return fmt.Errorf("publish ReorganizationRejected event: %w", err)
	}
	return nil
}

func (s *Service) HandleSituationUpdate(event events.Event) error {

	scenarioID := ""
	scenarioName := ""

	if scenario, ok := event.Payload.(simulation.Scenario); ok {

		scenarioID = scenario.ID
		scenarioName = scenario.Name

	}

	totalTimer := metrics.NewTimer()
	startTime := time.Now()

	fmt.Println(
		"Reorganization service received:",
		event.Type,
	)

	s.MissionID = event.MissionID
	prompt := BuildPrompt(
		s.DomainRegistry.IDs(),
		s.AgentRegistry.Roles(),
		"",
		fmt.Sprintf(
			"%v",
			event.Payload,
		),
	)

	originalPrompt := prompt
	// ////////////////////////////////////////
	var intent *llm.ReorganizationIntent

	var parseErr error

	var err error

	var attemptsUsed int

	var llmLatency time.Duration

	var blockchainLatency time.Duration

	var hierarchyLatency time.Duration

	for attempt := 1; attempt <= MaxReorganizationRetries; attempt++ {

		fmt.Println(
			"LLM Generation Attempt",
			attempt,
			"/",
			MaxReorganizationRetries,
		)

		llmStart := time.Now()

		llmTimer := metrics.NewTimer()

		answer, err := s.Client.Generate(prompt)

		llmLatency = llmTimer.Elapsed()

		if err != nil {

			fmt.Println(
				"LLM reorganization error:",
				err,
			)

			continue
		}

		fmt.Println("RAW LLM RESPONSE:")
		fmt.Println(answer)

		intent, parseErr =
			llm.ParseReorganizationIntent(answer)

		fmt.Println(
			"TRE LLM latency:",
			time.Since(llmStart),
		)
		if parseErr == nil {

			attemptsUsed = attempt

			break
		}

		fmt.Println(
			"Invalid reorganization JSON:",
			parseErr,
		)

		feedback := FeedbackFromError(parseErr)

		fmt.Println("TRE Feedback:")
		fmt.Println(feedback.Message)

		for _, h := range feedback.Hints {
			fmt.Println(" -", h)
		}

		prompt = s.FeedbackGenerator.RetryPrompt(
			originalPrompt,
			feedback,
		)

		fmt.Println("TRE Retry Prompt:")
		fmt.Println(prompt)

	}

	if parseErr != nil {

		fmt.Println(
			"TRE failed after retries:",
			parseErr,
		)

		s.saveFailedExperiment(
			scenarioID,
			scenarioName,
			"LLM",
			parseErr.Error(),
			attemptsUsed,
			0,
			llmLatency,
			0,
			0,
			totalTimer.Elapsed(),
		)

		return nil
	}

	////////////////////////////////////////////

	repairs := []string{}

	if s.TREEnabled {

		repairs = validator.RepairIntent(
			intent,
			s.AgentRegistry,
		)

		fmt.Println(
			"TRE repairs:",
			repairs,
		)

	}

	fmt.Println(
		"Generated reorganization:",
		*intent,
	)

	// //////////////////////////////////////
	err = validator.ValidateIntent(
		*intent,
		s.DomainRegistry,
	)

	if err != nil {

		fmt.Println(
			"Intent validation failed:",
			err,
		)
		////////////////////////////////////////////////////////
		publishErr := s.publishRejection(event.MissionID, err.Error())

		s.saveFailedExperiment(
			scenarioID,
			scenarioName,
			"IntentValidation",
			err.Error(),
			attemptsUsed,
			len(repairs),
			llmLatency,
			0,
			0,
			totalTimer.Elapsed(),
		)

		if publishErr != nil {
			return fmt.Errorf("IntentValidation rejection event: %w", publishErr)
		}

		return nil
	}

	fmt.Println(
		"✓ Reorganization intent validated",
	)

	err = s.PolicyEngine.ValidateOrganization(
		*intent,
	)

	if err != nil {

		fmt.Println(
			"Organization policy rejected:",
			err,
		)

		publishErr := s.publishRejection(event.MissionID, err.Error())

		s.saveFailedExperiment(
			scenarioID,
			scenarioName,
			"OrganizationPolicy",
			err.Error(),
			attemptsUsed,
			len(repairs),
			llmLatency,
			0,
			0,
			totalTimer.Elapsed(),
		)

		if publishErr != nil {
			return fmt.Errorf("OrganizationPolicy rejection event: %w", publishErr)
		}

		return nil
	}

	err = s.PolicyEngine.ValidateCoordinator(
		*intent,
		"Evacuation",
	)

	if err != nil {

		fmt.Println(
			"Coordinator policy rejected:",
			err,
		)

		publishErr := s.publishRejection(event.MissionID, err.Error())

		s.saveFailedExperiment(
			scenarioID,
			scenarioName,
			"CoordinatorPolicy",
			err.Error(),
			attemptsUsed,
			len(repairs),
			llmLatency,
			0,
			0,
			totalTimer.Elapsed(),
		)

		if publishErr != nil {
			return fmt.Errorf("CoordinatorPolicy rejection event: %w", publishErr)
		}

		return nil
	}

	err = s.PolicyEngine.ValidateActivation(
		*intent,
	)

	if err != nil {

		fmt.Println(
			"Activation policy rejected:",
			err,
		)

		publishErr := s.publishRejection(event.MissionID, err.Error())

		s.saveFailedExperiment(
			scenarioID,
			scenarioName,
			"ActivationPolicy",
			err.Error(),
			attemptsUsed,
			len(repairs),
			llmLatency,
			0,
			0,
			totalTimer.Elapsed(),
		)

		if publishErr != nil {
			return fmt.Errorf("ActivationPolicy rejection event: %w", publishErr)
		}

		return nil
	}

	fmt.Println(
		"✓ Policy validation completed",
	)

	governanceStart := time.Now()

	blockchainTimer := metrics.NewTimer()

	decision, err :=
		s.Governance.ApproveReorganization(
			blockchain.GovernanceRequest{
				MissionID: s.MissionID,
				Action:    "DynamicReorganization",
				Proposal:  *intent,
			},
			*intent,
		)

	if err != nil {

		fmt.Println(
			"Blockchain error:",
			err,
		)

		s.saveFailedExperiment(
			scenarioID,
			scenarioName,
			"BlockchainError",
			err.Error(),
			attemptsUsed,
			len(repairs),
			llmLatency,
			blockchainTimer.Elapsed(),
			0,
			totalTimer.Elapsed(),
		)

		return nil
	}

	if !decision.Approved {

		reason := "blockchain rejected reorganization"

		fmt.Println(
			reason,
		)

		s.saveFailedExperiment(
			scenarioID,
			scenarioName,
			"BlockchainRejected",
			reason,
			attemptsUsed,
			len(repairs),
			llmLatency,
			blockchainTimer.Elapsed(),
			0,
			totalTimer.Elapsed(),
		)

		return nil
	}

	fmt.Println(
		"Blockchain governance latency:",
		time.Since(governanceStart),
	)
	blockchainLatency = blockchainTimer.Elapsed()
	fmt.Println(
		"✓ Blockchain approved:",
		decision.TransactionID,
	)

	hierarchyStart := time.Now()
	hierarchyTimer := metrics.NewTimer()

	err = hierarchy.ApplyReorganization(
		s.Hierarchy,
		*intent,
		s.AgentRegistry,
		s.Policies,
		s.EventBus,
		s.MissionID,
	)

	if err != nil {

		fmt.Println(
			"Hierarchy update failed:",
			err,
		)

		s.saveFailedExperiment(
			scenarioID,
			scenarioName,
			"HierarchyUpdate",
			err.Error(),
			attemptsUsed,
			len(repairs),
			llmLatency,
			blockchainLatency,
			0,
			totalTimer.Elapsed(),
		)

		return nil
	}

	fmt.Println(
		"✓ Hierarchy reorganized",
	)
	hierarchyLatency = hierarchyTimer.Elapsed()

	totalLatency := totalTimer.Elapsed()

	fmt.Println(
		"Total reorganization latency:",
		totalLatency,
	)

	result := metrics.NewTREExperimentResult(
		metrics.NextExperimentID(
			"experiments/results.json",
		),
		scenarioID,
		scenarioName,
		scenarioName,
		s.Client.ModelName(),
		s.Campaign,
		true,
		len(repairs) == 0,
		len(repairs),
		attemptsUsed-1,
		totalLatency,
		llmLatency,
		blockchainLatency,
		hierarchyLatency,
		decision.TransactionID,
		decision.BlockNumber,
	)

	err = metrics.SaveExperimentResult(
		"experiments/results.json",
		result,
	)

	if err != nil {

		fmt.Println(
			"Failed saving experiment result:",
			err,
		)
	}

	fmt.Println(
		"Hierarchy update latency:",
		time.Since(hierarchyStart),
	)

	fmt.Println(
		"Total reorganization latency:",
		time.Since(startTime),
	)
	return nil
}
func (s *Service) saveFailedExperiment(
	scenarioID string,
	scenarioName string,
	stage string,
	reason string,
	attemptsUsed int,
	repairs int,
	llmLatency time.Duration,
	blockchainLatency time.Duration,
	hierarchyLatency time.Duration,
	totalLatency time.Duration,
) {

	result := metrics.NewTREExperimentResult(
		metrics.NextExperimentID("experiments/results.json"),
		scenarioID,
		scenarioName,
		scenarioName,
		s.Client.ModelName(),
		s.Campaign,
		false, // success
		false, // first pass
		repairs,
		attemptsUsed-1,
		totalLatency,
		llmLatency,
		blockchainLatency,
		hierarchyLatency,
		"",
		0,
	)

	result.Stage = stage
	result.FailureReason = reason

	if err := metrics.SaveExperimentResult(
		"experiments/results.json",
		result,
	); err != nil {

		fmt.Println(
			"Failed saving experiment result:",
			err,
		)
	}
}
