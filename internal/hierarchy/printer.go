package hierarchy

import "fmt"

func Print(h Hierarchy) {

	fmt.Println("\n========== GENERATED HIERARCHY ==========")

	fmt.Println("Mission:", h.Mission)

	for _, node := range h.Nodes {

		fmt.Println("\nDomain:", node.Domain)

		if node.Coordinator {
			fmt.Println("Coordinator Domain")
		}

		fmt.Println("Agents:")

		for _, agent := range node.Agents {

			fmt.Printf(
				"  - %s | %s | Role: %s\n",
				agent.ID,
				agent.Name,
				agent.Role,
			)
		}
	}
}
