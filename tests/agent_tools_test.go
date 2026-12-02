package tests

import (
	"strings"
	"testing"

	servicecatalog "github.com/veltylabs/service_catalog"
	"webtyp.com/agenttools"
	"webtyp.com/definitioncheck"
	"webtyp.com/model"
	"webtyp.com/palette"
	"webtyp.com/router"
)

// Lo que la app abre a un agente (appkit.App.OpenToAgents) se arma así: cada acción ofrecida da una herramienta, borrar
// pide confirmación y el color se nombra con la paleta (D18).
func TestSpecialty_OffersEveryActionToAgents(t *testing.T) {
	if err := definitioncheck.CheckRules(servicecatalog.SpecialtyModel); err != nil {
		t.Fatal(err)
	}
	modules := []model.ModuleDefinition{servicecatalog.Definition, palette.Definition}
	for _, action := range []model.Action{model.Create, model.Read, model.Update, model.Delete} {
		op := router.Operation{Module: servicecatalog.ModelName, Entity: servicecatalog.SpecialtyModel.Name, Action: action}
		tool, err := agenttools.For(op, &servicecatalog.SpecialtyModel, modules)
		if err != nil {
			t.Fatalf("%s: %v", op, err)
		}
		if tool.AsksFirst != (action == model.Delete) {
			t.Errorf("%s: only delete asks the person first", op)
		}
		if action == model.Update && (!strings.Contains(tool.InputSchema, `"which"`) || !strings.Contains(tool.InputSchema, `"tone"`)) {
			t.Errorf("update names the specialty and its color: %s", tool.InputSchema)
		}
	}
}
