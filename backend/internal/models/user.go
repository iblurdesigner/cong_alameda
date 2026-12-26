package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID                     uuid.UUID `json:"id" db:"id"`
	Nombre                 string    `json:"nombre" db:"nombre"`
	Telefono               *string   `json:"telefono,omitempty" db:"telefono"`
	TelefonoValidado       bool      `json:"telefono_validado" db:"telefono_validado"`
	Email                  string    `json:"email" db:"email"`
	Password               string    `json:"-" db:"password"`
	Rol                    Rol               `json:"rol" db:"rol"`
	Activo                 bool              `json:"activo" db:"activo"`
	EstadoAprobacion       EstadoAprobacion  `json:"estado_aprobacion" db:"estado_aprobacion"`
	NotificacionesEmail    bool      `json:"notificaciones_email" db:"notificaciones_email"`
	NotificacionesWhatsapp bool      `json:"notificaciones_whatsapp" db:"notificaciones_whatsapp"`
	CreatedAt              time.Time `json:"created_at" db:"created_at"`
	UpdatedAt              time.Time `json:"updated_at" db:"updated_at"`
}

type EstadoAprobacion string

const (
	EstadoAprobacionPendiente EstadoAprobacion = "PENDIENTE"
	EstadoAprobacionAprobado  EstadoAprobacion = "APROBADO"
	EstadoAprobacionRechazado EstadoAprobacion = "RECHAZADO"
)

func (e EstadoAprobacion) IsValid() bool {
	switch e {
	case EstadoAprobacionPendiente, EstadoAprobacionAprobado, EstadoAprobacionRechazado:
		return true
	}
	return false
}

type Rol string

const (
	RolSuperAdmin      Rol = "SUPER_ADMIN"
	RolSuperintendente Rol = "SUPERINTENDENTE"
	RolAnciano         Rol = "ANCIANO"
	RolVisitante       Rol = "VISITANTE"
)

func (r Rol) IsValid() bool {
	switch r {
	case RolSuperAdmin, RolSuperintendente, RolAnciano, RolVisitante:
		return true
	}
	return false
}

func (r Rol) CanCreateCasa() bool {
	return r == RolSuperAdmin || r == RolSuperintendente
}

func (r Rol) CanUpdateCasa() bool {
	return r == RolSuperAdmin || r == RolSuperintendente
}

func (r Rol) CanDeleteCasa() bool {
	return r == RolSuperAdmin || r == RolSuperintendente
}

func (r Rol) CanCreateVisita() bool {
	return r == RolSuperAdmin || r == RolSuperintendente
}

func (r Rol) CanUpdateVisita() bool {
	return r == RolSuperAdmin || r == RolSuperintendente || r == RolVisitante
}

func (r Rol) CanViewAllCasas() bool {
	return r == RolSuperAdmin || r == RolSuperintendente || r == RolAnciano
}

func (r Rol) CanViewAllVisitas() bool {
	return r == RolSuperAdmin || r == RolSuperintendente || r == RolAnciano
}

func (r Rol) CanViewOwnVisitas() bool {
	return r == RolVisitante
}

func (r Rol) CanReceiveNotifications() bool {
	return r == RolSuperAdmin || r == RolSuperintendente || r == RolAnciano
}

func (r Rol) CanManageUsers() bool {
	return r == RolSuperAdmin
}
