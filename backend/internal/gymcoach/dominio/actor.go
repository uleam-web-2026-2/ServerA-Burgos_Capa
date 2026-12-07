package dominio

const (
	RolCliente    = "cliente"
	RolEntrenador = "entrenador"
)

type Actor struct {
	UsuarioID    uint
	Nombre       string
	Rol          string
	ClienteID    uint
	EntrenadorID uint
}
