package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type SmartContract struct{ contractapi.Contract }

func main() {
	cc, err := contractapi.NewChaincode(new(SmartContract))
	if err != nil {
		fmt.Printf("Error create chaincode: %s\n", err.Error())
		return
	}
	if err := cc.Start(); err != nil {
		fmt.Printf("Error starting chaincode: %s\n", err.Error())
	}
}

func putAudit(ctx contractapi.TransactionContextInterface, kind, op, key string, before, after interface{}) error {
	txID := ctx.GetStub().GetTxID()
	tsProto, err := ctx.GetStub().GetTxTimestamp()
	if err != nil {
		return fmt.Errorf("get tx timestamp: %w", err)
	}
	ts := time.Unix(tsProto.Seconds, int64(tsProto.Nanos)).UTC().Format(time.RFC3339Nano)
	auditID := fmt.Sprintf("AUDIT_%s_%s", kind, txID)

	audit := struct {
		DocType string      `json:"docType"`
		Kind    string      `json:"kind"`
		Op      string      `json:"op"`
		Key     string      `json:"key"`
		Ts      string      `json:"ts"`
		TxID    string      `json:"txId"`
		Before  interface{} `json:"before"`
		After   interface{} `json:"after"`
	}{
		DocType: "audit",
		Kind:    kind,
		Op:      op,
		Key:     key,
		Ts:      ts,
		TxID:    txID,
		Before:  before,
		After:   after,
	}

	b, _ := json.Marshal(audit)
	return ctx.GetStub().PutState(auditID, b)
}

func (s *SmartContract) ListarAuditoria(ctx contractapi.TransactionContextInterface, filtrosJSON string) ([]map[string]interface{}, error) {
	selector := map[string]interface{}{"docType": "audit"}

	if filtrosJSON != "" && filtrosJSON != "{}" {
		var filtros map[string]interface{}
		if err := json.Unmarshal([]byte(filtrosJSON), &filtros); err == nil {
			for k, v := range filtros {
				selector[k] = v
			}
		}
	}

	query := map[string]interface{}{
		"selector": selector,
		"sort":     []map[string]string{{"ts": "desc"}},
	}
	qb, _ := json.Marshal(query)

	it, err := ctx.GetStub().GetQueryResult(string(qb))
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var result []map[string]interface{}
	for it.HasNext() {
		kv, _ := it.Next()
		var doc map[string]interface{}
		_ = json.Unmarshal(kv.Value, &doc)
		result = append(result, doc)
	}
	return result, nil
}
