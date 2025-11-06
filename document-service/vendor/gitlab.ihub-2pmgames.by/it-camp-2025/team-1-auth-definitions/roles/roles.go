package roles

type Role string

const (
	Admin      Role = "admin"
	HR         Role = "hr"
	Manager    Role = "manager"
	Specialist Role = "specialist"
)

func IsValid(roleStr string) bool {
	role := Role(roleStr)

	switch role {
	case Admin, HR, Manager, Specialist:
		return true
	default:
		return false
	}
}
