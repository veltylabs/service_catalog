//go:build !wasm

package stories

import (
	servicecatalog "github.com/veltylabs/service_catalog"
	"github.com/veltylabs/service_catalog/ui"
	"webtyp.com/apptest"
	"webtyp.com/model"
)

// AgentChangesSpecialtyColor: un agente de IA cambia el color de una especialidad nombrando la especialidad y el color
// como los dice la persona, nunca con ids (D17, D18), y al leerla ve el color por su nombre.
var AgentChangesSpecialtyColor = apptest.Story[Given]{
	ID:   "IA-CATALOG-01",
	Says: "Un agente cambia el color de Pediatría a Esmeralda nombrando ambos",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)
		g.AddColor(admin, "Esmeralda")
		AddSpecialty(admin, "pe", "Pediatría")

		admin.OpenScreen(ui.SpecialtiesID).
			CallAgentTool(servicecatalog.SpecialtyModel, model.Update, `{"which":"Pediatría","tone":"Esmeralda"}`).
			ExpectReply("Pediatría")
		admin.CallAgentTool(servicecatalog.SpecialtyModel, model.Read, `{"search":"Pediatría"}`).
			ExpectReply(`"tone":"Esmeralda"`)
	},
}
