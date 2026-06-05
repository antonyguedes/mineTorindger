package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/segmentio/kafka-go"
)

type TelemetryEvent struct {
	ID                 string  `json:"id"`
	MachineID          string  `json:"machineId"`
	Timestamp          string  `json:"timestamp"`
	FuelConsumedLiters float64 `json:"fuelConsumedLiters"`
}

func main() {
	log.Println("Iniciando Simulador Cat MineStar (Publicando no Kafka)")

	w := &kafka.Writer{
		Addr:     kafka.TCP("localhost:9092"),
		Topic:    "minestar-telemetry",
		Balancer: &kafka.LeastBytes{},
	}

	defer w.Close()

	machines := []string{"TRUCK_01", "TRUCK_02", "TRUCK_03", "BULLDOZER_01", "EXCAVATOR_01", "LOADER_01"}

	// Inicializa gerador aleatório
	rand.Seed(time.Now().UnixNano())

	// Gera uma mensagem a cada 5 segundos
	for {
		machine := machines[rand.Intn(len(machines))]
		fuel := 50.0 + rand.Float64()*450.0 // combustível aleatório entre 50 e 500 litros
		recordID := fmt.Sprintf("REC_KAFKA_%d", time.Now().Unix())

		event := TelemetryEvent{
			ID:                 recordID,
			MachineID:          machine,
			Timestamp:          time.Now().UTC().Format(time.RFC3339),
			FuelConsumedLiters: fuel,
		}

		eventJSON, _ := json.Marshal(event)

		err := w.WriteMessages(context.Background(),
			kafka.Message{
				Key:   []byte(machine),
				Value: eventJSON,
			},
		)

		if err != nil {
			log.Printf("❌ Falha ao enviar mensagem para o Kafka: %v", err)
		} else {
			log.Printf("✅ Evento publicado para %s (Combustível: %.2f L)", machine, fuel)
		}

		time.Sleep(5 * time.Second)
	}
}
