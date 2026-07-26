package blockchain

import "fmt"

func (l *Ledger) PrintAudit() {

    fmt.Println()
    fmt.Println("===== BLOCKCHAIN AUDIT =====")

    for _, tx := range l.Transactions {

        fmt.Println("----------------------------")
        fmt.Println("Transaction ID:", tx.ID)
        fmt.Println("Type:", tx.Type)
        fmt.Println("Mission:", tx.MissionID)
        fmt.Println("Actor:", tx.Actor)
        fmt.Println("Action:", tx.Action)
        fmt.Println("Status:", tx.Status)
        fmt.Println("Time:", tx.Timestamp)
    }

    fmt.Println("============================")
}