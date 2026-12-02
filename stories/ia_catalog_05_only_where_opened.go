//go:build !wasm

package stories

import (
	"github.com/veltylabs/service_catalog/ui"
	"webtyp.com/apptest"
)

// AgentToolsOnlyWhereOpened: una pantalla cuya entidad no está abierta a los agentes no ofrece ninguna herramienta. Servicios
// no ofrece acciones (ServiceModel sin OfferedToAgents), así que ninguna app puede abrirla (appkit.App.OpenToAgents).
var AgentToolsOnlyWhereOpened = apptest.Story[Given]{
	ID:   "IA-CATALOG-05",
	Says: "La pantalla de Servicios, que no está abierta a agentes, no les ofrece herramientas",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)

		admin.OpenScreen(ui.ServicesID).ExpectNoAgentTools()
	},
}
