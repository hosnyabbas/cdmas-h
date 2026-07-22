package validator

import (
	"fmt"

	"github.com/hosny/CDHMAS/internal/llm"
)

func ValidateOrganizationPolicy(
	intent llm.ReorganizationIntent,
) error {

	switch intent.Coordinator {

	case "MedicalManagement":
		return fmt.Errorf(
			"MedicalManagement cannot coordinate evacuation missions",
		)

	case "CommunicationManagement":
		return fmt.Errorf(
			"CommunicationManagement cannot coordinate evacuation missions",
		)
	}

	return nil
}
