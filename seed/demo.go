//go:build wasm

package seed

import (
	servicecatalog "github.com/veltylabs/service_catalog"
	"github.com/veltylabs/service_catalog/ui"
	"webtyp.com/crud"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
	"webtyp.com/unixid"
	"webtyp.com/view"
)

const demoTenantID = "tenant-1"

// Demo crea una demostración ejecutable del catálogo sobre una base en memoria con los datos semilla. Un error al armar
// el módulo o al sembrar se devuelve: la demo nunca arranca a medias.
//
// Ejemplo: demo, err := seed.Demo()
func Demo() (view.Demo, error) {
	db := orm.New(mem.New())
	ids, err := unixid.NewUnixID()
	if err != nil {
		return view.Demo{}, err
	}
	mod, err := servicecatalog.New(db, servicecatalog.Deps{TenantID: demoTenantID, IDs: ids})
	if err != nil {
		return view.Demo{}, err
	}
	if _, err := Load(mod, demoTenantID); err != nil {
		return view.Demo{}, err
	}
	return view.Demo{
		Label:      "Catálogo de Servicios",
		Timezone:   "America/Santiago",
		ActingAs:   "u1",
		Modules:    []crud.Module{mod},
		Migrations: nil,
		Screens: func(d view.BrowserDeps) []view.Screen {
			return ui.Screens(d)
		},
	}, nil
}
