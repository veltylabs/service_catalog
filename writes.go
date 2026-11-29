package servicecatalog

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/time"
)

// Los métodos Go que escriben (los usan una importación, el seed y la migración) pasan por las mismas reglas de negocio
// que las operaciones de la pantalla (rule_*.go), en una transacción del store del módulo: un solo camino para cada
// regla. El tenant es siempre el de la instalación (Deps.TenantID); el que trae el registro no se usa para escribir.

// internalCall es quien llama cuando escribe el propio módulo desde Go (importación, seed, migración): sin usuario de
// sesión. Ninguna regla de este módulo depende del usuario.
var internalCall = crud.CurrentUser{}

// Columnas que escribe una actualización (todas menos id y tenant_id).
var (
	specialtyColumns = []string{Specialty_.Prefix, Specialty_.Name, Specialty_.Tone, Specialty_.Description, Specialty_.Position,
		Specialty_.IsPublished, Specialty_.UpdatedAt}
	serviceColumns = []string{Service_.SpecialtyId, Service_.Sku, Service_.Name, Service_.Description, Service_.TaxTreatment,
		Service_.Price, Service_.Currency, Service_.IsActive, Service_.UpdatedAt}
	agreementColumns = []string{ServiceAgreement_.ServiceId, ServiceAgreement_.Insurer, ServiceAgreement_.Code, ServiceAgreement_.Price,
		ServiceAgreement_.IsActive, ServiceAgreement_.UpdatedAt}
	supplyColumns = []string{ServiceSupply_.ServiceId, ServiceSupply_.ItemId, ServiceSupply_.Quantity, ServiceSupply_.UpdatedAt}
)

// UpsertSpecialty crea una especialidad (sin id) o la actualiza; el prefijo no puede repetirse (ErrSpecialtyPrefixExists).
//
// Ejemplo: spec, err := cat.UpsertSpecialty(Specialty{Prefix: "md", Name: "Medicina general", IsPublished: true})
func (m *Module) UpsertSpecialty(spec Specialty) (Specialty, error) {
	spec.UpdatedAt = time.NowNano()
	err := m.store.Atomic(func(tx crud.Tx) error {
		if spec.Id == "" {
			spec.Id = m.ids.NewID()
			if _, err := spec.Create(internalCall, tx, m); err != nil {
				return err
			}
			return tx.Create(&spec)
		}
		var old Specialty
		if err := tx.ReadOne(&old, spec.Id); err != nil {
			return ErrSpecialtyNotFound
		}
		if _, err := spec.Update(internalCall, tx, &old, specialtyColumns, m); err != nil {
			return err
		}
		return tx.UpdateFields(&spec, spec.Id, specialtyColumns)
	})
	return spec, err
}

// DeleteSpecialty borra una especialidad sin servicios (ErrSpecialtyInUse si los tiene).
//
// Ejemplo: err := cat.DeleteSpecialty("tenant-1", "spec-id")
func (m *Module) DeleteSpecialty(tenantId, id string) error {
	return m.store.Atomic(func(tx crud.Tx) error {
		var spec Specialty
		if err := tx.ReadOne(&spec, id); err != nil {
			return ErrSpecialtyNotFound
		}
		if _, err := spec.Delete(internalCall, tx, m); err != nil {
			return err
		}
		return tx.Delete(&Specialty{}, id)
	})
}

// CreateService crea un servicio con las reglas de la pantalla: moneda aceptada, tratamiento tributario, precio y SKU
// que no se repite (ErrAlreadyExists).
//
// Ejemplo: svc, err := cat.CreateService(Service{Sku: "mdcong", Name: "Consulta", Price: 25000, Currency: "CLP", IsActive: true, TaxTreatment: TaxExempt})
func (m *Module) CreateService(item Service) (Service, error) {
	item.Id = m.ids.NewID()
	item.UpdatedAt = time.NowNano()
	if err := model.ValidateFields(byte(model.Create), &item); err != nil {
		return Service{}, err
	}
	err := m.store.Atomic(func(tx crud.Tx) error {
		if _, err := item.Create(internalCall, tx, m); err != nil {
			return err
		}
		return tx.Create(&item)
	})
	if err != nil {
		return Service{}, err
	}
	return item, nil
}

// UpdateService guarda todos los campos editables de un servicio existente con las reglas de la pantalla.
//
// Ejemplo: svc.Price = 30000; svc, err := cat.UpdateService(svc)
func (m *Module) UpdateService(item Service) (Service, error) {
	item.UpdatedAt = time.NowNano()
	err := m.store.Atomic(func(tx crud.Tx) error {
		var old Service
		if err := tx.ReadOne(&old, item.Id); err != nil {
			return ErrNotFound
		}
		if _, err := item.Update(internalCall, tx, &old, serviceColumns, m); err != nil {
			return err
		}
		return tx.UpdateFields(&item, item.Id, serviceColumns)
	})
	if err != nil {
		return Service{}, err
	}
	return item, nil
}

// DeactivateService deja un servicio inactivo (no se ofrece; su historia queda).
//
// Ejemplo: err := cat.DeactivateService("tenant-1", "svc-id")
func (m *Module) DeactivateService(tenantId, id string) error {
	return m.store.Atomic(func(tx crud.Tx) error {
		var svc Service
		if err := tx.ReadOne(&svc, id); err != nil {
			return ErrNotFound
		}
		svc.IsActive, svc.UpdatedAt = false, time.NowNano()
		return tx.UpdateFields(&svc, id, []string{Service_.IsActive, Service_.UpdatedAt})
	})
}

// DeleteService borra un servicio.
//
// Ejemplo: err := cat.DeleteService("tenant-1", "svc-id")
func (m *Module) DeleteService(tenantId, id string) error {
	return m.store.Atomic(func(tx crud.Tx) error {
		var svc Service
		if err := tx.ReadOne(&svc, id); err != nil {
			return ErrNotFound
		}
		if _, err := svc.Delete(internalCall, tx, m); err != nil {
			return err
		}
		return tx.Delete(&Service{}, id)
	})
}

// UpsertServiceAgreement crea un convenio de precio con una aseguradora (sin id) o lo actualiza.
//
// Ejemplo: agr, err := cat.UpsertServiceAgreement(ServiceAgreement{ServiceId: "svc-id", Insurer: "Isapre", Price: 15000, IsActive: true})
func (m *Module) UpsertServiceAgreement(a ServiceAgreement) (ServiceAgreement, error) {
	a.UpdatedAt = time.NowNano()
	err := m.store.Atomic(func(tx crud.Tx) error {
		if a.Id == "" {
			a.Id = m.ids.NewID()
			if _, err := a.Create(internalCall, tx, m); err != nil {
				return err
			}
			return tx.Create(&a)
		}
		var old ServiceAgreement
		if err := tx.ReadOne(&old, a.Id); err != nil {
			return ErrNotFound
		}
		if _, err := a.Update(internalCall, tx, &old, agreementColumns, m); err != nil {
			return err
		}
		return tx.UpdateFields(&a, a.Id, agreementColumns)
	})
	return a, err
}

// DeleteServiceAgreement borra un convenio.
//
// Ejemplo: err := cat.DeleteServiceAgreement("tenant-1", "agr-id")
func (m *Module) DeleteServiceAgreement(tenantId, id string) error {
	return m.store.Atomic(func(tx crud.Tx) error {
		var a ServiceAgreement
		if err := tx.ReadOne(&a, id); err != nil {
			return ErrNotFound
		}
		return tx.Delete(&ServiceAgreement{}, id)
	})
}

// UpsertServiceSupply crea una línea de receta (sin id) o la actualiza: el servicio existe (ErrNotFound), la cantidad
// es > 0 (ErrQuantity) y un insumo aparece una sola vez por servicio (ErrSupplyLineExists).
//
// Ejemplo: line, err := cat.UpsertServiceSupply(ServiceSupply{ServiceId: "s-1", ItemId: "item-1", Quantity: 2})
func (m *Module) UpsertServiceSupply(s ServiceSupply) (ServiceSupply, error) {
	s.UpdatedAt = time.NowNano()
	err := m.store.Atomic(func(tx crud.Tx) error {
		var svc Service
		if err := tx.ReadOne(&svc, s.ServiceId); err != nil {
			return ErrNotFound
		}
		if s.Id == "" {
			s.Id = m.ids.NewID()
			if _, err := s.Create(internalCall, tx, m); err != nil {
				return err
			}
			return tx.Create(&s)
		}
		var old ServiceSupply
		if err := tx.ReadOne(&old, s.Id); err != nil {
			return ErrNotFound
		}
		if _, err := s.Update(internalCall, tx, &old, supplyColumns, m); err != nil {
			return err
		}
		return tx.UpdateFields(&s, s.Id, supplyColumns)
	})
	return s, err
}

// DeleteServiceSupply borra una línea de la receta.
//
// Ejemplo: err := cat.DeleteServiceSupply("tenant-1", "supply-1")
func (m *Module) DeleteServiceSupply(tenantId, id string) error {
	return m.store.Atomic(func(tx crud.Tx) error {
		var line ServiceSupply
		if err := tx.ReadOne(&line, id); err != nil {
			return ErrNotFound
		}
		return tx.Delete(&ServiceSupply{}, id)
	})
}
