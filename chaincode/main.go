package main

import (
	"log"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
	"mineTorindger/chaincode/contract"
)

func main() {
	emissionsContract := new(contract.EmissionContract)

	cc, err := contractapi.NewChaincode(emissionsContract)
	if err != nil {
		log.Panicf("Error creating mineTorindger chaincode: %v", err)
	}

	if err := cc.Start(); err != nil {
		log.Panicf("Error starting mineTorindger chaincode: %v", err)
	}
}
