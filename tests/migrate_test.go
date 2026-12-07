package tests

import (
	"testing"

	"webtyp.com/ddl"
	"webtyp.com/model"

	servicecatalog "github.com/veltylabs/service_catalog"
	"github.com/veltylabs/service_catalog/migrate"
)

// migrationModels son las tablas de este repo en orden de clave foránea: el orden en que Migrate las crea.
func migrationModels() []model.Model {
	return []model.Model{&servicecatalog.Specialty{}, &servicecatalog.Service{}, &servicecatalog.ServiceSupply{}, &servicecatalog.ServiceAgreement{}}
}

// Migrate crea las tablas de este repo en orden de clave foránea. Agregar columnas o detenerse ante un error es
// trabajo de ddl.Sync y se prueba en ddl.
func TestMigrate_CreatesTablesInForeignKeyOrder(t *testing.T) {
	tables, err := ddl.Capture([]ddl.Step{{Name: "migrate", Run: migrate.Migrate}})
	if err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	want := migrationModels()
	if len(tables) != len(want) {
		t.Fatalf("got %d tables, want %d: %+v", len(tables), len(want), tables)
	}
	for i, m := range want {
		if got := tables[i].Model.ModelName(); got != m.ModelName() {
			t.Errorf("table %d: got %s, want %s (foreign-key order)", i, got, m.ModelName())
		}
	}
}
