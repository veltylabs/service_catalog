//go:build !wasm

// Package stories trae lo que las historias de usuario de otros dominios necesitan del catálogo, hecho por su propia
// pantalla, como lo haría el administrador. Corre con webtyp.com/apptest.
package stories

import (
	servicecatalog "github.com/veltylabs/service_catalog"
	"github.com/veltylabs/service_catalog/ui"
	"webtyp.com/apptest"
	"webtyp.com/widget"
)

// crudToggle es el botón «+» de la lista (layout/crudview): abre una ficha nueva.
const crudToggle = "cv-crudtoggle"

// Given es lo que las historias del catálogo necesitan de otros dominios, armado por la app.
type Given struct {
	SetUpAdmin         func(ses *apptest.Session)
	AddProfessional    func(admin *apptest.Session, rut, name, specialty string)
	EnableForStaff     func(admin *apptest.Session, durationMin string)
	OpenBooking        func(admin *apptest.Session)
	PickSpecialtyChip  func(admin *apptest.Session, specialty string)
	SignInAdmin        func(ses *apptest.Session)
	// AddColor agrega un color con ese nombre a la paleta de la clínica, por su pantalla (las historias de IA nombran el color).
	AddColor func(admin *apptest.Session, name string)
	// SignInWithRole agrega a una persona con ese rol de la app y abre su sesión en una ventana propia.
	SignInWithRole func(app *apptest.RunningApp, admin *apptest.Session, role string) *apptest.Session
	// RoleThatCannotDelete es un rol de la app que trabaja con todos los registros pero no borra (model.WorksWithAllRecords).
	RoleThatCannotDelete string
}

// All son las historias de usuario del catálogo de servicios (y sincronización en vivo de registros).
var All = apptest.Stories[Given]{
	CreateServiceAppearsInBooking,
	LiveSyncAcrossSessions,
	AgentChangesSpecialtyColor,
	AgentAddsSpecialty,
	AgentDeleteAsksFirst,
	AgentWithoutPermissionSaysSo,
	AgentToolsOnlyWhereOpened,
}

// AddSpecialty agrega una especialidad en «Especialidades» con su prefijo (2 letras) y su nombre, desde la sesión del
// administrador, y espera a verla en la lista. Es la categoría que después habilita un box (room_layout).
//
// Ejemplo: stories.AddSpecialty(admin, "md", "Medicina general")
func AddSpecialty(admin *apptest.Session, prefix, name string) {
	admin.OpenScreen(ui.SpecialtiesID)
	admin.FindButton(crudToggle).Click()
	admin.FindButton(crudToggle).ExpectState(widget.Open) // la ficha nueva ya está dibujada
	admin.FillField(servicecatalog.Specialty_.Prefix, prefix)
	admin.FillField(servicecatalog.Specialty_.Name, name)
	admin.ExpectPageText(name)
	admin.FindButton(crudToggle).Click()
}

// AddService agrega un servicio activo en «Servicios» (eligiendo la primera especialidad, exento y CLP) y cierra la ficha.
func AddService(admin *apptest.Session, sku, name, price string) {
	admin.OpenScreen(ui.ServicesID)
	admin.FindButton(crudToggle).Click()
	admin.FindButton(crudToggle).ExpectState(widget.Open)
	admin.ChooseOption(servicecatalog.Service_.SpecialtyId, 1)
	admin.FillField(servicecatalog.Service_.Sku, sku)
	admin.FillField(servicecatalog.Service_.Name, name)
	admin.ChooseOption(servicecatalog.Service_.TaxTreatment, 1)
	admin.FillField(servicecatalog.Service_.Price, price)
	admin.Check(servicecatalog.Service_.IsActive)
	admin.ChooseOption(servicecatalog.Service_.Currency, 1)
	admin.ExpectPageText(name)
	admin.FindButton(crudToggle).Click()
}
