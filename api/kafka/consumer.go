package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/antonyguedes/mineTorindger/api/fabric"
	"github.com/segmentio/kafka-go"
)

type TelemetryEvent struct {
	ID                 string  `json:"id"`
	MachineID          string  `json:"machineId"`
	Timestamp          string  `json:"timestamp"`
	FuelConsumedLiters float64 `json:"fuelConsumedLiters"`
}

// StartConsumer escuta o tópico do Kafka e encaminha os eventos para o Hyperledger Fabric
func StartConsumer() {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:   []string{"localhost:9092"},
		Topic:     "minestar-telemetry",
		Partition: 0,
		MinBytes:  10e3, // 10KB
		MaxBytes:  10e6, // 10MB
	})

	log.Println("[Kafka Consumer] Escutando o tópico 'minestar-telemetry'...")

	for {
		m, err := r.ReadMessage(context.Background())
		if err != nil {
			log.Printf("[Kafka Consumer] Erro ao ler mensagem: %v\n", err)
			break
		}

		var event TelemetryEvent
		if err := json.Unmarshal(m.Value, &event); err != nil {
			log.Printf("[Kafka Consumer] Erro ao deserializar JSON: %v. Raw: %s\n", err, string(m.Value))
			continue
		}

		fuelStr := fmt.Sprintf("%f", event.FuelConsumedLiters)

		// Submete a transação ao Fabric
		_, err = fabric.Contract.SubmitTransaction("RecordConsumption", event.ID, event.MachineID, event.Timestamp, fuelStr)
		if err != nil {
			log.Printf("[Kafka Consumer] ❌ Falha ao enviar para o Fabric para o ID %s: %v\n", event.ID, err)
		} else {
			log.Printf("[Kafka Consumer] ✅ Gravado %s no Ledger do Fabric (Equipamento: %s, Combustível: %.2fL)\n", event.ID, event.MachineID, event.FuelConsumedLiters)
		}
	}

	if err := r.Close(); err != nil {
		log.Printf("[Kafka Consumer] falha ao fechar o leitor: %v\n", err)
	}
}
