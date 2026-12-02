//go:build !wasm

package stories

import (
	servicecatalog "github.com/veltylabs/service_catalog"
	"github.com/veltylabs/service_catalog/ui"
	"webtyp.com/apptest"
	"webtyp.com/model"
)

// AgentDeleteAsksFirst: la herramienta de borrar especialidades llega al agente marcada para que la persona confirme
// antes (WebMCP consequentialHint, AgentAsksFirst); cambiar no la pide.
var AgentDeleteAsksFirst = apptest.Story[Given]{
	ID:   "IA-CATALOG-03",
	Says: "Borrar una especialidad pide confirmación a la persona antes",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)

		admin.OpenScreen(ui.SpecialtiesID).
			ExpectAgentToolAsksFirst(servicecatalog.SpecialtyModel, model.Delete)
	},
}
