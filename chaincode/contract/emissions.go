package contract

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// EmissionContract provê funções para gerenciar Emissões
type EmissionContract struct {
	contractapi.Contract
}

// EmissionRecord descreve os detalhes básicos de um registro de emissão
type EmissionRecord struct {
	ID                 string  `json:"id"`
	MachineID          string  `json:"machineId"`
	Timestamp          string  `json:"timestamp"`
	FuelConsumedLiters float64 `json:"fuelConsumedLiters"`
	CO2eEmissions      float64 `json:"co2eEmissions"`
	CalculationMethod  string  `json:"calculationMethod"`
}

// DieselEmissionFactor é a constante usada para conversão (kg CO2e por litro de diesel)
// Fonte: Adaptado do GHG Protocol para fins de demonstração
const DieselEmissionFactor = 2.68

// InitLedger adiciona um conjunto básico de registros ao ledger (opcional)
func (s *EmissionContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
	fmt.Println("Ledger de Emissões mineTorindger inicializado com sucesso.")
	return nil
}

// RecordConsumption recebe dados brutos de consumo, calcula emissões e salva no ledger
func (s *EmissionContract) RecordConsumption(ctx contractapi.TransactionContextInterface, id string, machineId string, timestamp string, fuelLiters float64) error {
	
	// Verifica se já existe
	exists, err := s.RecordExists(ctx, id)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("o registro %s já existe no ledger", id)
	}

	// Calcula Emissões baseado no GHG Protocol (simplificado para diesel)
	co2e := fuelLiters * DieselEmissionFactor

	record := EmissionRecord{
		ID:                 id,
		MachineID:          machineId,
		Timestamp:          timestamp,
		FuelConsumedLiters: fuelLiters,
		CO2eEmissions:      co2e,
		CalculationMethod:  "GHG Protocol - Fator Diesel 2.68 kgCO2e/L",
	}

	recordJSON, err := json.Marshal(record)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(id, recordJSON)
}

// ReadRecord retorna o registro armazenado no estado mundial com o id informado
func (s *EmissionContract) ReadRecord(ctx contractapi.TransactionContextInterface, id string) (*EmissionRecord, error) {
	recordJSON, err := ctx.GetStub().GetState(id)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler o estado mundial: %v", err)
	}
	if recordJSON == nil {
		return nil, fmt.Errorf("o registro %s não existe", id)
	}

	var record EmissionRecord
	err = json.Unmarshal(recordJSON, &record)
	if err != nil {
		return nil, err
	}

	return &record, nil
}

// RecordExists retorna verdadeiro quando o ativo com o ID informado existe no estado mundial
func (s *EmissionContract) RecordExists(ctx contractapi.TransactionContextInterface, id string) (bool, error) {
	recordBytes, err := ctx.GetStub().GetState(id)
	if err != nil {
		return false, fmt.Errorf("falha ao ler o estado mundial: %v", err)
	}

	return recordBytes != nil, nil
}

// GetAllRecords retorna todos os registros encontrados no estado mundial
func (s *EmissionContract) GetAllRecords(ctx contractapi.TransactionContextInterface) ([]*EmissionRecord, error) {
	// A consulta por intervalo com strings vazias para startKey e endKey realiza uma
	// busca aberta em todos os ativos no namespace do chaincode.
	resultsIterator, err := ctx.GetStub().GetStateByRange("", "")
	if err != nil {
		return nil, err
	}
	defer resultsIterator.Close()

	var records []*EmissionRecord
	for resultsIterator.HasNext() {
		queryResponse, err := resultsIterator.Next()
		if err != nil {
			return nil, err
		}

		var record EmissionRecord
		err = json.Unmarshal(queryResponse.Value, &record)
		if err != nil {
			return nil, err
		}
		records = append(records, &record)
	}

	return records, nil
}
