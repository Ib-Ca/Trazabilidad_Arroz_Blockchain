package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// === Modelo de Molienda ===
type Molienda struct {
	DocType          string  `json:"docType"`
	ID               string  `json:"id"`
	Hora             string  `json:"hora"`
	MolineroTurno    string  `json:"molinero_turno"`
	BL               float64 `json:"bl"`
	TR               float64 `json:"tr"`
	PL               float64 `json:"pl"`
	E                float64 `json:"e"`
	Cascara          float64 `json:"cascara"`
	PorcEntradaSel   float64 `json:"porc_entrada_selectora"`
	PorcSalidaSel    float64 `json:"porc_salida_selectora"`
	NSilo            string  `json:"n_silo"`
	Variedad         string  `json:"variedad"`
	Pulmon1          float64 `json:"pulmon1"`
	Pulmon2          float64 `json:"pulmon2"`
	MotivoParadaProd string  `json:"motivo_parada_produccion"`
}

// === CRUD de Molienda ===

// RegistrarMolienda (con auditoría)
func (s *SmartContract) RegistrarMolienda(ctx contractapi.TransactionContextInterface, dataJSON string) error {
	var m Molienda
	if err := json.Unmarshal([]byte(dataJSON), &m); err != nil {
		return fmt.Errorf("JSON inválido: %v", err)
	}
	if m.ID == "" {
		return fmt.Errorf("el campo 'id' es obligatorio")
	}
	exists, err := s.MoliendaExiste(ctx, m.ID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("la molienda %s ya existe", m.ID)
	}

	m.DocType = "molienda"
	key := "MOLIENDA_" + m.ID

	data, _ := json.Marshal(m)
	if err := ctx.GetStub().PutState(key, data); err != nil {
		return fmt.Errorf("error al guardar molienda: %v", err)
	}

	// Audit: create (before=nil, after=m)
	_ = putAudit(ctx, "molienda", "create", key, nil, m)

	return ctx.GetStub().SetEvent("RegistrarMolienda", data)
}

// EditarMolienda (con auditoría)
func (s *SmartContract) EditarMolienda(ctx contractapi.TransactionContextInterface, dataJSON string) error {
	var m Molienda
	if err := json.Unmarshal([]byte(dataJSON), &m); err != nil {
		return fmt.Errorf("JSON inválido: %v", err)
	}
	if m.ID == "" {
		return fmt.Errorf("el campo 'id' es obligatorio")
	}
	key := "MOLIENDA_" + m.ID

	// BEFORE
	beforeBytes, err := ctx.GetStub().GetState(key)
	if err != nil {
		return err
	}
	if beforeBytes == nil {
		return fmt.Errorf("la molienda %s no existe", m.ID)
	}
	var before Molienda
	_ = json.Unmarshal(beforeBytes, &before)

	// UPDATE
	m.DocType = "molienda"
	data, _ := json.Marshal(m)
	if err := ctx.GetStub().PutState(key, data); err != nil {
		return err
	}

	// Audit: update (before, after)
	_ = putAudit(ctx, "molienda", "update", key, before, m)

	return ctx.GetStub().SetEvent("EditarMolienda", data)
}

// EliminarMolienda (con auditoría)
func (s *SmartContract) EliminarMolienda(ctx contractapi.TransactionContextInterface, id string) error {
	key := "MOLIENDA_" + id

	// BEFORE
	beforeBytes, err := ctx.GetStub().GetState(key)
	if err != nil {
		return err
	}
	if beforeBytes == nil {
		return fmt.Errorf("la molienda %s no existe", id)
	}
	var before Molienda
	_ = json.Unmarshal(beforeBytes, &before)

	// DELETE
	if err := ctx.GetStub().DelState(key); err != nil {
		return fmt.Errorf("error al eliminar molienda: %v", err)
	}

	// Audit: delete (before, after=nil)
	_ = putAudit(ctx, "molienda", "delete", key, before, nil)

	return ctx.GetStub().SetEvent("EliminarMolienda", []byte(id))
}

// ConsultarMolienda
func (s *SmartContract) ConsultarMolienda(ctx contractapi.TransactionContextInterface, id string) (*Molienda, error) {
	data, err := ctx.GetStub().GetState("MOLIENDA_" + id)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, fmt.Errorf("molienda %s no encontrada", id)
	}
	var m Molienda
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// ListarMoliendas
func (s *SmartContract) ListarMoliendas(ctx contractapi.TransactionContextInterface) ([]Molienda, error) {
	q := `{"selector":{"docType":"molienda"}}`
	return s.queryMoliendas(ctx, q)
}

// BuscarMoliendas
func (s *SmartContract) BuscarMoliendas(ctx contractapi.TransactionContextInterface, filtrosJSON string) ([]Molienda, error) {
	var filtros map[string]interface{}
	if err := json.Unmarshal([]byte(filtrosJSON), &filtros); err != nil {
		return nil, fmt.Errorf("filtros inválidos: %v", err)
	}

	selector := map[string]interface{}{"docType": "molienda"}
	for k, v := range filtros {
		selector[k] = v
	}
	query := map[string]interface{}{"selector": selector}
	queryBytes, _ := json.Marshal(query)
	return s.queryMoliendas(ctx, string(queryBytes))
}

// --- helpers ---
func (s *SmartContract) MoliendaExiste(ctx contractapi.TransactionContextInterface, id string) (bool, error) {
	data, err := ctx.GetStub().GetState("MOLIENDA_" + id)
	if err != nil {
		return false, err
	}
	return data != nil, nil
}

func (s *SmartContract) queryMoliendas(ctx contractapi.TransactionContextInterface, query string) ([]Molienda, error) {
	it, err := ctx.GetStub().GetQueryResult(query)
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var out []Molienda
	for it.HasNext() {
		kv, err := it.Next()
		if err != nil {
			return nil, err
		}
		var m Molienda
		if err := json.Unmarshal(kv.Value, &m); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}
