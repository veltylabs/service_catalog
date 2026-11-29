package tests

import (
	"testing"

	servicecatalog "github.com/veltylabs/service_catalog"
)

// Lo que guardan los métodos Go del módulo (los que usan una importación, el seed y la migración) se lee después: un
// método que devuelve lo recibido sin escribirlo es un defecto (desde el 10-nov ninguno escribía).
func TestWriteMethods_PersistWhatTheyReturn(t *testing.T) {
	_, _, m := buildModule(t, "tenant-1")

	spec, err := m.UpsertSpecialty(servicecatalog.Specialty{TenantId: "tenant-1", Prefix: "md", Name: "Medicina general", IsPublished: true})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := m.GetSpecialtyByPrefix("tenant-1", "md"); err != nil || got.Id != spec.Id || spec.Id == "" {
		t.Fatalf("UpsertSpecialty must persist: got %+v, %v (returned id %q)", got, err, spec.Id)
	}
	spec.Name = "Medicina General"
	if _, err := m.UpsertSpecialty(spec); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.GetSpecialtyByPrefix("tenant-1", "md"); got.Name != "Medicina General" {
		t.Fatalf("UpsertSpecialty must update the name, got %q", got.Name)
	}

	svc, err := m.CreateService(servicecatalog.Service{TenantId: "tenant-1", SpecialtyId: spec.Id, Sku: "mdcong", Name: "Consulta general",
		TaxTreatment: servicecatalog.TaxExempt, Price: 0, Currency: servicecatalog.CurrencyCLP})
	if err != nil {
		t.Fatal(err)
	}
	found, err := m.FindBySKU("tenant-1", "mdcong")
	if err != nil || found.Id != svc.Id || svc.Id == "" {
		t.Fatalf("CreateService must persist: got %+v, %v", found, err)
	}
	if _, err := m.CreateService(servicecatalog.Service{TenantId: "tenant-1", SpecialtyId: spec.Id, Sku: "mdcong", Name: "Otra",
		TaxTreatment: servicecatalog.TaxExempt, Currency: servicecatalog.CurrencyCLP}); err != servicecatalog.ErrAlreadyExists {
		t.Fatalf("a repeated SKU goes through the same rule as the screen, expected ErrAlreadyExists, got %v", err)
	}

	found.Price, found.IsActive = 25000, true
	if _, err := m.UpdateService(found); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.FindBySKU("tenant-1", "mdcong"); got.Price != 25000 || !got.IsActive {
		t.Fatalf("UpdateService must persist price and state, got %+v", got)
	}
	if err := m.DeactivateService("tenant-1", svc.Id); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.FindBySKU("tenant-1", "mdcong"); got.IsActive {
		t.Fatalf("DeactivateService must persist, got %+v", got)
	}

	agr, err := m.UpsertServiceAgreement(servicecatalog.ServiceAgreement{TenantId: "tenant-1", ServiceId: svc.Id, Insurer: "Isapre", Price: 15000, IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	if list, _ := m.ListServiceAgreements("tenant-1", svc.Id); len(list) != 1 || list[0].Id != agr.Id {
		t.Fatalf("UpsertServiceAgreement must persist, got %+v", list)
	}
	if err := m.DeleteServiceAgreement("tenant-1", agr.Id); err != nil {
		t.Fatal(err)
	}
	if list, _ := m.ListServiceAgreements("tenant-1", svc.Id); len(list) != 0 {
		t.Fatalf("DeleteServiceAgreement must persist, got %+v", list)
	}

	line, err := m.UpsertServiceSupply(servicecatalog.ServiceSupply{TenantId: "tenant-1", ServiceId: svc.Id, ItemId: "item-1", Quantity: 2})
	if err != nil {
		t.Fatal(err)
	}
	if ids, qty, _ := m.ServiceRecipe("tenant-1", svc.Id); len(ids) != 1 || ids[0] != "item-1" || qty[0] != 2 {
		t.Fatalf("UpsertServiceSupply must persist, got %v %v", ids, qty)
	}
	if err := m.DeleteServiceSupply("tenant-1", line.Id); err != nil {
		t.Fatal(err)
	}

	if err := m.DeleteService("tenant-1", svc.Id); err != nil {
		t.Fatal(err)
	}
	if _, err := m.FindBySKU("tenant-1", "mdcong"); err != servicecatalog.ErrNotFound {
		t.Fatalf("DeleteService must persist, got %v", err)
	}
	if err := m.DeleteSpecialty("tenant-1", spec.Id); err != nil {
		t.Fatal(err)
	}
	if _, err := m.GetSpecialtyByPrefix("tenant-1", "md"); err == nil {
		t.Fatal("DeleteSpecialty must persist")
	}
}
