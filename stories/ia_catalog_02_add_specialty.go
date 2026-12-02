//go:build !wasm

package stories

import (
	servicecatalog "github.com/veltylabs/service_catalog"
	"github.com/veltylabs/service_catalog/ui"
	"webtyp.com/apptest"
	"webtyp.com/model"
)

// AgentAddsSpecialty: un agente de IA agrega una especialidad y la persona la ve aparecer en su lista sin recargar.
var AgentAddsSpecialty = apptest.Story[Given]{
	ID:   "IA-CATALOG-02",
	Says: "Un agente agrega Kinesiología (KI) y aparece en la lista de Especialidades",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)

		admin.OpenScreen(ui.SpecialtiesID).
			CallAgentTool(servicecatalog.SpecialtyModel, model.Create, `{"prefix":"KI","name":"Kinesiología"}`).
			ExpectReply("Kinesiología")
		admin.ExpectPageText("Kinesiología")
	},
}
