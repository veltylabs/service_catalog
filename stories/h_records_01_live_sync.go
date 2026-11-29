//go:build !wasm

package stories

import (
	"github.com/veltylabs/service_catalog/ui"
	"webtyp.com/apptest"
)

// LiveSyncAcrossSessions: dos sesiones abiertas en la misma pantalla; lo que una crea aparece en la otra sin recargar.
var LiveSyncAcrossSessions = apptest.Story[Given]{
	ID:   "H-RECORDS-01",
	Says: "Lo que una sesión edita se ve en la otra sin recargar (2 sesiones)",
	Run: func(app *apptest.RunningApp, g Given) {
		ses1 := app.NewSession()
		g.SetUpAdmin(ses1)

		ses2 := app.NewSession()
		g.SignInAdmin(ses2)
		ses2.OpenScreen(ui.SpecialtiesID)

		// La sesión 1 crea una especialidad nueva; la sesión 2 (sin recargar) la ve aparecer sola.
		AddSpecialty(ses1, "kd", "Kinesiología")
		ses2.ExpectPageText("Kinesiología")
	},
}
