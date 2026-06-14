package security

// Role mirrors workspace_members.role.
type Role string

const (
	RoleOwner  Role = "owner"
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
	RoleViewer Role = "viewer"
)

// rank orders roles for hierarchical permission checks.
var rank = map[Role]int{
	RoleViewer: 0,
	RoleMember: 1,
	RoleAdmin:  2,
	RoleOwner:  3,
}

// permissionFloor is the minimum role required for a permission.
var permissionFloor = map[string]Role{
	"chat:read":       RoleViewer,
	"chat:write":      RoleMember,
	"providers:read":  RoleMember,
	"providers:write": RoleAdmin,
	"knowledge:read":  RoleViewer,
	"knowledge:write": RoleMember,
	"memory:read":     RoleMember,
	"memory:write":    RoleMember,
	"agents:run":      RoleMember,
	"workspace:admin": RoleAdmin,
	"usage:read":      RoleMember,
}

// Can reports whether a role satisfies the floor required by a permission.
func Can(role Role, permission string) bool {
	floor, ok := permissionFloor[permission]
	if !ok {
		return false
	}
	return rank[role] >= rank[floor]
}
