package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// ===============================
//
//	Laboratorio_Prueba (modelo)
//
// ===============================
type LabPrueba struct {
	DocType    string  `json:"docType"` // "lab_prueba"
	ID         string  `json:"id"`      // p.ej. LP-0001
	Fecha      string  `json:"fecha"`   // yyyy-mm-dd
	CargaN     string  `json:"cargaN"`  // Carga N°
	Cliente    string  `json:"cliente"`
	Placas     string  `json:"placas"`
	TotalKg    float64 `json:"totalKg"`
	NFact      string  `json:"nFact"` // N° Fact
	Molino     string  `json:"molino"`
	Silo       string  `json:"silo"`
	Tanque     string  `json:"tanque"`
	Analizador string  `json:"analizador"`

	// Medidas / parámetros (floats para % o valores numéricos)
	H        float64 `json:"h"` // H° (humedad)
	Enteros  float64 `json:"enteros"`
	Queb     float64 `json:"queb"`
	Ama      float64 `json:"ama"`
	Ard      float64 `json:"ard"`
	Yeso     float64 `json:"yeso"`
	PBlanca  float64 `json:"pBlanca"`
	PicManch float64 `json:"picManch"`
	Rojos    float64 `json:"rojos"`
	BI       float64 `json:"bi"`
	PI       float64 `json:"pi"`
}

// keys
func (s *SmartContract) labPrKey(id string) string { return "LABPR_" + id }

// existencia
func (s *SmartContract) LabPruebaExiste(ctx contractapi.TransactionContextInterface, id string) (bool, error) {
	b, err := ctx.GetStub().GetState(s.labPrKey(id))
	if err != nil {
		return false, err
	}
	return b != nil, nil
}

// query helper
func (s *SmartContract) queryLabPrueba(ctx contractapi.TransactionContextInterface, q string) ([]LabPrueba, error) {
	it, err := ctx.GetStub().GetQueryResult(q)
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var out []LabPrueba
	for it.HasNext() {
		kv, err := it.Next()
		if err != nil {
			return nil, err
		}
		var lp LabPrueba
		if err := json.Unmarshal(kv.Value, &lp); err != nil {
			return nil, err
		}
		out = append(out, lp)
	}
	return out, nil
}

// ===============================
//  CRUD + Auditoría
// ===============================

func (s *SmartContract) RegistrarLaboratorioPrueba(ctx contractapi.TransactionContextInterface, dataJSON string) error {
	var lp LabPrueba
	if err := json.Unmarshal([]byte(dataJSON), &lp); err != nil {
		return fmt.Errorf("JSON inválido: %v", err)
	}
	if lp.ID == "" {
		return fmt.Errorf("el campo 'id' es obligatorio")
	}
	exist, err := s.LabPruebaExiste(ctx, lp.ID)
	if err != nil {
		return err
	}
	if exist {
		return fmt.Errorf("laboratorio_prueba %s ya existe", lp.ID)
	}

	lp.DocType = "lab_prueba"
	b, _ := json.Marshal(lp)
	if err := ctx.GetStub().PutState(s.labPrKey(lp.ID), b); err != nil {
		return fmt.Errorf("error al guardar: %v", err)
	}
	_ = putAudit(ctx, "lab_prueba", "create", s.labPrKey(lp.ID), nil, lp)
	return ctx.GetStub().SetEvent("RegistrarLaboratorioPrueba", b)
}

func (s *SmartContract) EditarLaboratorioPrueba(ctx contractapi.TransactionContextInterface, dataJSON string) error {
	var nuevo LabPrueba
	if err := json.Unmarshal([]byte(dataJSON), &nuevo); err != nil {
		return fmt.Errorf("JSON inválido: %v", err)
	}
	if nuevo.ID == "" {
		return fmt.Errorf("el campo 'id' es obligatorio")
	}

	exist, err := s.LabPruebaExiste(ctx, nuevo.ID)
	if err != nil {
		return err
	}
	if !exist {
		return fmt.Errorf("no existe laboratorio_prueba %s", nuevo.ID)
	}

	oldBytes, _ := ctx.GetStub().GetState(s.labPrKey(nuevo.ID))
	var old LabPrueba
	_ = json.Unmarshal(oldBytes, &old)

	nuevo.DocType = "lab_prueba"
	nb, _ := json.Marshal(nuevo)
	if err := ctx.GetStub().PutState(s.labPrKey(nuevo.ID), nb); err != nil {
		return err
	}
	_ = putAudit(ctx, "lab_prueba", "update", s.labPrKey(nuevo.ID), old, nuevo)
	return ctx.GetStub().SetEvent("EditarLaboratorioPrueba", nb)
}

func (s *SmartContract) EliminarLaboratorioPrueba(ctx contractapi.TransactionContextInterface, id string) error {
	exist, err := s.LabPruebaExiste(ctx, id)
	if err != nil {
		return err
	}
	if !exist {
		return fmt.Errorf("no existe laboratorio_prueba %s", id)
	}

	oldBytes, _ := ctx.GetStub().GetState(s.labPrKey(id))
	var old LabPrueba
	_ = json.Unmarshal(oldBytes, &old)

	if err := ctx.GetStub().DelState(s.labPrKey(id)); err != nil {
		return fmt.Errorf("error al eliminar: %v", err)
	}
	_ = putAudit(ctx, "lab_prueba", "delete", s.labPrKey(id), old, nil)
	return ctx.GetStub().SetEvent("EliminarLaboratorioPrueba", []byte(id))
}

func (s *SmartContract) ConsultarLaboratorioPrueba(ctx contractapi.TransactionContextInterface, id string) (*LabPrueba, error) {
	b, err := ctx.GetStub().GetState(s.labPrKey(id))
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, fmt.Errorf("laboratorio_prueba %s no encontrado", id)
	}

	var lp LabPrueba
	if err := json.Unmarshal(b, &lp); err != nil {
		return nil, err
	}
	return &lp, nil
}

func (s *SmartContract) ListarLaboratorioPrueba(ctx contractapi.TransactionContextInterface) ([]LabPrueba, error) {
	q := `{"selector":{"docType":"lab_prueba"}}`
	return s.queryLabPrueba(ctx, q)
}

// filtros Mango dinámicos (e.g. {"cliente":"ACME"} o {"fecha":{"$gte":"2025-11-01","$lte":"2025-11-30"}})
func (s *SmartContract) BuscarLaboratorioPrueba(ctx contractapi.TransactionContextInterface, filtrosJSON string) ([]LabPrueba, error) {
	var filtros map[string]interface{}
	if err := json.Unmarshal([]byte(filtrosJSON), &filtros); err != nil {
		return nil, fmt.Errorf("filtros inválidos: %v", err)
	}
	selector := map[string]interface{}{"docType": "lab_prueba"}
	for k, v := range filtros {
		selector[k] = v
	}
	q := map[string]interface{}{"selector": selector}
	qb, _ := json.Marshal(q)
	return s.queryLabPrueba(ctx, string(qb))
}
