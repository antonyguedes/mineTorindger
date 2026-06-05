package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/antonyguedes/mineTorindger/api/fabric"
	"github.com/gin-gonic/gin"
)

type RecordConsumptionRequest struct {
	ID                 string  `json:"id" binding:"required"`
	MachineID          string  `json:"machineId" binding:"required"`
	Timestamp          string  `json:"timestamp" binding:"required"`
	FuelConsumedLiters float64 `json:"fuelConsumedLiters" binding:"required"`
}

// RecordConsumption handles POST /emissions
func RecordConsumption(c *gin.Context) {
	var req RecordConsumptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fuelStr := fmt.Sprintf("%f", req.FuelConsumedLiters)

	// Submit transaction to the ledger
	_, err := fabric.Contract.SubmitTransaction("RecordConsumption", req.ID, req.MachineID, req.Timestamp, fuelStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to submit transaction: %v", err)})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Consumption recorded successfully",
		"id":      req.ID,
	})
}

// GetAllRecords handles GET /emissions
func GetAllRecords(c *gin.Context) {
	// Evaluate transaction (query) from the ledger
	result, err := fabric.Contract.EvaluateTransaction("GetAllRecords")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to evaluate transaction: %v", err)})
		return
	}

	var records []map[string]interface{}
	if err := json.Unmarshal(result, &records); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to parse result: %v", err)})
		return
	}

	if records == nil {
		records = make([]map[string]interface{}, 0)
	}

	c.JSON(http.StatusOK, records)
}

// GetRecordByID handles GET /emissions/:id
func GetRecordByID(c *gin.Context) {
	id := c.Param("id")

	result, err := fabric.Contract.EvaluateTransaction("ReadRecord", id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("Record not found: %v", err)})
		return
	}

	var record map[string]interface{}
	if err := json.Unmarshal(result, &record); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to parse result: %v", err)})
		return
	}

	c.JSON(http.StatusOK, record)
}
