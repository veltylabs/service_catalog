package servicecatalog

import "webtyp.com/fmt"

// CategoryOptions entrega las especialidades del catálogo como opciones
// {id, nombre}: es lo que room_layout pide como categorías de un box
// (roomlayout.CategoryReader), sin que ninguno importe al otro.
//
// Ejemplo: opts, err := catalog.CategoryOptions(tenantID)
func (m *Module) CategoryOptions(tenantID string) ([]fmt.KeyValue, error) {
	list, err := m.ListSpecialties(tenantID)
	if err != nil {
		return nil, err
	}
	out := make([]fmt.KeyValue, 0, len(list))
	for _, sp := range list {
		out = append(out, fmt.KeyValue{Key: sp.Id, Value: sp.Name})
	}
	return out, nil
}

// ServiceOptions entrega los servicios activos del catálogo como opciones {id, nombre} para elegir en un desplegable
// (p. ej. al configurar qué servicios realiza un profesional en appointment_booking).
//
// Ejemplo: opts, err := catalog.ServiceOptions(tenantID)
func (m *Module) ServiceOptions(tenantID string) ([]fmt.KeyValue, error) {
	list, err := m.ListServices(tenantID, &Service{ActiveOnly: true})
	if err != nil {
		return nil, err
	}
	out := make([]fmt.KeyValue, 0, len(list))
	for _, svc := range list {
		out = append(out, fmt.KeyValue{Key: svc.Id, Value: svc.Name})
	}
	return out, nil
}
