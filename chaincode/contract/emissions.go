package contract

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// EmissionContract provides functions for managing an Emission
type EmissionContract struct {
	contractapi.Contract
}

// EmissionRecord describes the basic details of what makes up an emission record
type EmissionRecord struct {
	ID                 string  `json:"id"`
	MachineID          string  `json:"machineId"`
	Timestamp          string  `json:"timestamp"`
	FuelConsumedLiters float64 `json:"fuelConsumedLiters"`
	CO2eEmissions      float64 `json:"co2eEmissions"`
	CalculationMethod  string  `json:"calculationMethod"`
}

// DieselEmissionFactor is the constant used for conversion (kg CO2e per liter of diesel)
// Source: Adaptado do GHG Protocol para fins de demonstração
const DieselEmissionFactor = 2.68

// InitLedger adds a base set of records to the ledger (optional)
func (s *EmissionContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
	fmt.Println("Ledger de Emissões mineTorindger inicializado com sucesso.")
	return nil
}

// RecordConsumption receives raw consumption data, calculates emissions and saves to ledger
func (s *EmissionContract) RecordConsumption(ctx contractapi.TransactionContextInterface, id string, machineId string, timestamp string, fuelLiters float64) error {
	
	// Check if already exists
	exists, err := s.RecordExists(ctx, id)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("o registro %s já existe no ledger", id)
	}

	// Calculate Emissions based on GHG Protocol (simplified for diesel)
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

// ReadRecord returns the record stored in the world state with given id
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

// RecordExists returns true when asset with given ID exists in world state
func (s *EmissionContract) RecordExists(ctx contractapi.TransactionContextInterface, id string) (bool, error) {
	recordBytes, err := ctx.GetStub().GetState(id)
	if err != nil {
		return false, fmt.Errorf("falha ao ler o estado mundial: %v", err)
	}

	return recordBytes != nil, nil
}

// GetAllRecords returns all records found in world state
func (s *EmissionContract) GetAllRecords(ctx contractapi.TransactionContextInterface) ([]*EmissionRecord, error) {
	// range query with empty string for startKey and endKey does an
	// open-ended query of all assets in the chaincode namespace.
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
