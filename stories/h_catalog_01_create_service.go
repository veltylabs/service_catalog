//go:build !wasm

package stories

import "webtyp.com/apptest"

// CreateServiceAppearsInBooking: un servicio creado con precio y configurado con duración aparece en la pantalla de reservas.
var CreateServiceAppearsInBooking = apptest.Story[Given]{
	ID:   "H-CATALOG-01",
	Says: "Se crea un servicio con duración y precio y aparece en la reserva",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)

		AddSpecialty(admin, "md", "Medicina general")
		AddService(admin, "MD001", "Consulta médica", "25000")
		g.AddProfessional(admin, "12345678-5", "Dra. Ana Rojas", "Medicina general")
		g.EnableForStaff(admin, "30")

		g.OpenBooking(admin)
		g.PickSpecialtyChip(admin, "Medicina general")
		admin.ExpectPageText("Consulta médica")
		admin.ExpectPageText("30 min")
		admin.ExpectPageText("25000")
	},
}
