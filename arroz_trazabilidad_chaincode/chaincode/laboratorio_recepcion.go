package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// ===============================
//
//	Laboratorio_Recepción (modelo)
//
// ===============================
type LabRecepcion struct {
	DocType             string  `json:"docType"`        // "lab_recepcion"
	ID                  string  `json:"id"`             // ID único del registro (p.ej. LR-0001)
	NumeroAnalisis      string  `json:"numeroAnalisis"` // N° Analisis
	FechaMuestreo       string  `json:"fechaMuestreo"`  // Fecha Muestreo (yyyy-mm-dd)
	FechaEntrada        string  `json:"fechaEntrada"`   // Fecha entrada (yyyy-mm-dd)
	Especie             string  `json:"especie"`
	Variedad            string  `json:"variedad"`
	Categoria           string  `json:"categoria"`
	EmpresaProductora   string  `json:"empresaProductora"`
	MuestreadorRegN     string  `json:"muestreadorRegN"` // Muestreador Reg N°
	NLote               string  `json:"nLote"`           // N° Lote (del proveedor/campo)
	PesoLoteKg          float64 `json:"pesoLoteKg"`      // Peso lote
	Origen              string  `json:"origen"`
	TratamientoSemilla  string  `json:"tratamientoSemilla"`
	AnalisisSolicitados string  `json:"analisisSolicitados"` // texto o CSV; luego puedes cambiar a []string si quieres
	RecibidoPor         string  `json:"recibidoPor"`
	Observaciones       string  `json:"observaciones"`
}

// keys
func (s *SmartContract) labRecKey(id string) string { return "LABREC_" + id }

// existencia
func (s *SmartContract) LabRecepcionExiste(ctx contractapi.TransactionContextInterface, id string) (bool, error) {
	b, err := ctx.GetStub().GetState(s.labRecKey(id))
	if err != nil {
		return false, err
	}
	return b != nil, nil
}

// query helper
func (s *SmartContract) queryLabRecepcion(ctx contractapi.TransactionContextInterface, q string) ([]LabRecepcion, error) {
	it, err := ctx.GetStub().GetQueryResult(q)
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var out []LabRecepcion
	for it.HasNext() {
		kv, err := it.Next()
		if err != nil {
			return nil, err
		}
		var lr LabRecepcion
		if err := json.Unmarshal(kv.Value, &lr); err != nil {
			return nil, err
		}
		out = append(out, lr)
	}
	return out, nil
}

// ===============================
//  CRUD + Auditoría
// ===============================

func (s *SmartContract) RegistrarLaboratorioRecepcion(ctx contractapi.TransactionContextInterface, dataJSON string) error {
	var lr LabRecepcion
	if err := json.Unmarshal([]byte(dataJSON), &lr); err != nil {
		return fmt.Errorf("JSON inválido: %v", err)
	}
	if lr.ID == "" {
		return fmt.Errorf("el campo 'id' es obligatorio")
	}
	exist, err := s.LabRecepcionExiste(ctx, lr.ID)
	if err != nil {
		return err
	}
	if exist {
		return fmt.Errorf("laboratorio_recepcion %s ya existe", lr.ID)
	}

	lr.DocType = "lab_recepcion"
	b, _ := json.Marshal(lr)
	if err := ctx.GetStub().PutState(s.labRecKey(lr.ID), b); err != nil {
		return fmt.Errorf("error al guardar: %v", err)
	}
	_ = putAudit(ctx, "lab_recepcion", "create", s.labRecKey(lr.ID), nil, lr)
	return ctx.GetStub().SetEvent("RegistrarLaboratorioRecepcion", b)
}

func (s *SmartContract) EditarLaboratorioRecepcion(ctx contractapi.TransactionContextInterface, dataJSON string) error {
	var nuevo LabRecepcion
	if err := json.Unmarshal([]byte(dataJSON), &nuevo); err != nil {
		return fmt.Errorf("JSON inválido: %v", err)
	}
	if nuevo.ID == "" {
		return fmt.Errorf("el campo 'id' es obligatorio")
	}

	exist, err := s.LabRecepcionExiste(ctx, nuevo.ID)
	if err != nil {
		return err
	}
	if !exist {
		return fmt.Errorf("no existe laboratorio_recepcion %s", nuevo.ID)
	}

	oldBytes, _ := ctx.GetStub().GetState(s.labRecKey(nuevo.ID))
	var old LabRecepcion
	_ = json.Unmarshal(oldBytes, &old)

	nuevo.DocType = "lab_recepcion"
	nb, _ := json.Marshal(nuevo)
	if err := ctx.GetStub().PutState(s.labRecKey(nuevo.ID), nb); err != nil {
		return err
	}
	_ = putAudit(ctx, "lab_recepcion", "update", s.labRecKey(nuevo.ID), old, nuevo)
	return ctx.GetStub().SetEvent("EditarLaboratorioRecepcion", nb)
}

func (s *SmartContract) EliminarLaboratorioRecepcion(ctx contractapi.TransactionContextInterface, id string) error {
	exist, err := s.LabRecepcionExiste(ctx, id)
	if err != nil {
		return err
	}
	if !exist {
		return fmt.Errorf("no existe laboratorio_recepcion %s", id)
	}

	oldBytes, _ := ctx.GetStub().GetState(s.labRecKey(id))
	var old LabRecepcion
	_ = json.Unmarshal(oldBytes, &old)

	if err := ctx.GetStub().DelState(s.labRecKey(id)); err != nil {
		return fmt.Errorf("error al eliminar: %v", err)
	}
	_ = putAudit(ctx, "lab_recepcion", "delete", s.labRecKey(id), old, nil)
	return ctx.GetStub().SetEvent("EliminarLaboratorioRecepcion", []byte(id))
}

func (s *SmartContract) ConsultarLaboratorioRecepcion(ctx contractapi.TransactionContextInterface, id string) (*LabRecepcion, error) {
	b, err := ctx.GetStub().GetState(s.labRecKey(id))
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, fmt.Errorf("laboratorio_recepcion %s no encontrado", id)
	}

	var lr LabRecepcion
	if err := json.Unmarshal(b, &lr); err != nil {
		return nil, err
	}
	return &lr, nil
}

func (s *SmartContract) ListarLaboratorioRecepcion(ctx contractapi.TransactionContextInterface) ([]LabRecepcion, error) {
	q := `{"selector":{"docType":"lab_recepcion"}}`
	return s.queryLabRecepcion(ctx, q)
}

// filtros Mango dinámicos (ej: {"nLote":"L-001"}  ó  {"fechaEntrada":{"$gte":"2025-11-01","$lte":"2025-11-30"}})
func (s *SmartContract) BuscarLaboratorioRecepcion(ctx contractapi.TransactionContextInterface, filtrosJSON string) ([]LabRecepcion, error) {
	var filtros map[string]interface{}
	if err := json.Unmarshal([]byte(filtrosJSON), &filtros); err != nil {
		return nil, fmt.Errorf("filtros inválidos: %v", err)
	}
	selector := map[string]interface{}{"docType": "lab_recepcion"}
	for k, v := range filtros {
		selector[k] = v
	}
	q := map[string]interface{}{"selector": selector}
	qb, _ := json.Marshal(q)
	return s.queryLabRecepcion(ctx, string(qb))
}
