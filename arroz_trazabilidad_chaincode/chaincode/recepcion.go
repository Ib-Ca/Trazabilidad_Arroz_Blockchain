package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// ===== Modelo: Recepción =====
type Recepcion struct {
	DocType     string  `json:"docType"` // "recepcion"
	ID          string  `json:"id"`      // sugerencia: N° Orden o identificador interno único
	Fecha       string  `json:"fecha"`   // yyyy-mm-dd
	NOrden      int64   `json:"n_orden"` // N° Orden
	Chofer      string  `json:"chofer"`
	CodInterno  string  `json:"cod_interno"`
	OrigenFinca string  `json:"origen_finca"`
	Parcela     string  `json:"parcela"`
	Variedad    string  `json:"variedad"`
	KgBruto     float64 `json:"kg_bruto"`
	KgTara      float64 `json:"kg_tara"`
	KgNeto      float64 `json:"kg_neto"`
	Humedad     float64 `json:"h"`       // H°
	CE          float64 `json:"ce"`      // Conductividad, si aplica
	TolvaN      string  `json:"tolva_n"` // Tolva N°
	Observacion string  `json:"observaciones"`
}

// ===== CRUD Recepción =====

func (s *SmartContract) RegistrarRecepcion(ctx contractapi.TransactionContextInterface, dataJSON string) error {
	var r Recepcion
	if err := json.Unmarshal([]byte(dataJSON), &r); err != nil {
		return fmt.Errorf("JSON inválido: %v", err)
	}
	if r.ID == "" {
		return fmt.Errorf("el campo 'id' es obligatorio")
	}
	exists, err := s.RecepcionExiste(ctx, r.ID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("la recepción %s ya existe", r.ID)
	}

	r.DocType = "recepcion"
	key := "RECEP_" + r.ID
	b, _ := json.Marshal(r)

	if err := ctx.GetStub().PutState(key, b); err != nil {
		return fmt.Errorf("error al guardar recepción: %v", err)
	}
	// AUDIT create
	_ = putAudit(ctx, "recepcion", "create", key, nil, r)

	return ctx.GetStub().SetEvent("RegistrarRecepcion", b)
}

func (s *SmartContract) EditarRecepcion(ctx contractapi.TransactionContextInterface, dataJSON string) error {
	var r Recepcion
	if err := json.Unmarshal([]byte(dataJSON), &r); err != nil {
		return fmt.Errorf("JSON inválido: %v", err)
	}
	if r.ID == "" {
		return fmt.Errorf("el campo 'id' es obligatorio")
	}
	key := "RECEP_" + r.ID

	// BEFORE
	beforeBytes, err := ctx.GetStub().GetState(key)
	if err != nil {
		return err
	}
	if beforeBytes == nil {
		return fmt.Errorf("la recepción %s no existe", r.ID)
	}
	var before Recepcion
	_ = json.Unmarshal(beforeBytes, &before)

	// UPDATE
	r.DocType = "recepcion"
	b, _ := json.Marshal(r)
	if err := ctx.GetStub().PutState(key, b); err != nil {
		return err
	}

	// AUDIT update
	_ = putAudit(ctx, "recepcion", "update", key, before, r)

	return ctx.GetStub().SetEvent("EditarRecepcion", b)
}

func (s *SmartContract) EliminarRecepcion(ctx contractapi.TransactionContextInterface, id string) error {
	key := "RECEP_" + id

	// BEFORE
	beforeBytes, err := ctx.GetStub().GetState(key)
	if err != nil {
		return err
	}
	if beforeBytes == nil {
		return fmt.Errorf("la recepción %s no existe", id)
	}
	var before Recepcion
	_ = json.Unmarshal(beforeBytes, &before)

	// DELETE
	if err := ctx.GetStub().DelState(key); err != nil {
		return fmt.Errorf("error al eliminar recepción: %v", err)
	}

	// AUDIT delete
	_ = putAudit(ctx, "recepcion", "delete", key, before, nil)

	return ctx.GetStub().SetEvent("EliminarRecepcion", []byte(id))
}

func (s *SmartContract) ConsultarRecepcion(ctx contractapi.TransactionContextInterface, id string) (*Recepcion, error) {
	b, err := ctx.GetStub().GetState("RECEP_" + id)
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, fmt.Errorf("recepción %s no encontrada", id)
	}
	var r Recepcion
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *SmartContract) ListarRecepciones(ctx contractapi.TransactionContextInterface) ([]Recepcion, error) {
	q := `{"selector":{"docType":"recepcion"}}`
	return s.queryRecepciones(ctx, q)
}

func (s *SmartContract) BuscarRecepciones(ctx contractapi.TransactionContextInterface, filtrosJSON string) ([]Recepcion, error) {
	var filtros map[string]interface{}
	if err := json.Unmarshal([]byte(filtrosJSON), &filtros); err != nil {
		return nil, fmt.Errorf("filtros inválidos: %v", err)
	}
	selector := map[string]interface{}{"docType": "recepcion"}
	for k, v := range filtros {
		selector[k] = v
	}
	q := map[string]interface{}{"selector": selector}
	qBytes, _ := json.Marshal(q)
	return s.queryRecepciones(ctx, string(qBytes))
}

// ===== helpers =====

func (s *SmartContract) RecepcionExiste(ctx contractapi.TransactionContextInterface, id string) (bool, error) {
	b, err := ctx.GetStub().GetState("RECEP_" + id)
	if err != nil {
		return false, err
	}
	return b != nil, nil
}

func (s *SmartContract) queryRecepciones(ctx contractapi.TransactionContextInterface, query string) ([]Recepcion, error) {
	it, err := ctx.GetStub().GetQueryResult(query)
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var out []Recepcion
	for it.HasNext() {
		kv, err := it.Next()
		if err != nil {
			return nil, err
		}
		var r Recepcion
		if err := json.Unmarshal(kv.Value, &r); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}
