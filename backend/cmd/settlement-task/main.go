package main

import (
	"encoding/json"
	"log"
	"os"
	"strconv"
	"sts-backend/internal/config"
	"sts-backend/internal/database"
	"sts-backend/internal/services"
	"time"
)

func main() {
	startTime := time.Now()
	loc := services.GetSriLankaLocation()
	log.Printf("[%s] Starting standalone settlement check...", time.Now().In(loc).Format(time.RFC3339))

	cfg := config.LoadConfig()
	database.InitConnectionOnly(cfg)
	defer func() {
		if database.DB != nil {
			_ = database.DB.Close()
		}
	}()

	bypassReserve := true
	if envVal := os.Getenv("SETTLEMENT_BYPASS_RESERVE"); envVal != "" {
		if parsed, err := strconv.ParseBool(envVal); err == nil {
			bypassReserve = parsed
		}
	}

	settlementService := services.NewSettlementService(database.DB)
	result, err := settlementService.RunMidnightProcess(bypassReserve)
	if err != nil {
		log.Fatalf("❌ Settlement check failed after %v: %v", time.Since(startTime).Round(time.Millisecond), err)
	}

	output, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		log.Printf("✅ Settlement check completed in %v: %+v", time.Since(startTime).Round(time.Millisecond), result)
	} else {
		log.Printf("✅ Settlement check completed in %v.\nResult:\n%s", time.Since(startTime).Round(time.Millisecond), string(output))
	}
}
