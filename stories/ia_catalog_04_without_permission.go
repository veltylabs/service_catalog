//go:build !wasm

package stories

import (
	servicecatalog "github.com/veltylabs/service_catalog"
	"github.com/veltylabs/service_catalog/ui"
	"webtyp.com/apptest"
	"webtyp.com/model"
)

// AgentWithoutPermissionSaysSo: una persona que no puede borrar le pide al agente borrar una especialidad; el servidor
// lo rechaza y el agente lo dice en palabras claras (sin códigos como «403»), y la especialidad sigue ahí.
var AgentWithoutPermissionSaysSo = apptest.Story[Given]{
	ID:   "IA-CATALOG-04",
	Says: "Sin permiso para borrar, el agente responde «sin permiso» y no cambia nada",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)
		person := g.SignInWithRole(app, admin, g.RoleThatCannotDelete)
		AddSpecialty(admin, "pe", "Pediatría")

		person.OpenScreen(ui.SpecialtiesID).
			CallAgentTool(servicecatalog.SpecialtyModel, model.Delete, `{"which":"Pediatría"}`).
			ExpectRefused("no permission")
		person.CallAgentTool(servicecatalog.SpecialtyModel, model.Read, `{"search":"Pediatría"}`).
			ExpectReply("Pediatría")
	},
}
