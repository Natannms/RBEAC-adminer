 
package rbac

import (
    "github.com/valeai/multitenant-auth-service/internal/models"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/rbac"
)

type AccessControlService struct {
    grantRepo    repo.GrantRepository
    roleRepo     repo.RoleRepository
    permRepo     repo.PermissionRepository
    orgGrantRepo repo.OrgRBACRepository
}

func NewAccessControlService(grant repo.GrantRepository, role repo.RoleRepository, perm repo.PermissionRepository, org repo.OrgRBACRepository) *AccessControlService {
    return &AccessControlService{grantRepo: grant, roleRepo: role, permRepo: perm, orgGrantRepo: org}
}

func (s *AccessControlService) GrantRoleToUser(userID, roleID uint) error { return s.grantRepo.GrantRoleToUser(userID, roleID) }
func (s *AccessControlService) RevokeRoleFromUser(userID, roleID uint) error { return s.grantRepo.RevokeRoleFromUser(userID, roleID) }
func (s *AccessControlService) GrantPermissionToUser(userID, permID uint) error { return s.grantRepo.GrantPermissionToUser(userID, permID) }
func (s *AccessControlService) RevokePermissionFromUser(userID, permID uint) error { return s.grantRepo.RevokePermissionFromUser(userID, permID) }

func (s *AccessControlService) GrantRoleToUserOrg(orgID, userID, roleID uint) error {
    return s.orgGrantRepo.GrantRoleToUser(orgID, userID, roleID)
}
func (s *AccessControlService) RevokeRoleFromUserOrg(orgID, userID, roleID uint) error {
    return s.orgGrantRepo.RevokeRoleFromUser(orgID, userID, roleID)
}
func (s *AccessControlService) GrantPermissionToUserOrg(orgID, userID, permID uint) error {
    return s.orgGrantRepo.GrantPermissionToUser(orgID, userID, permID)
}
func (s *AccessControlService) RevokePermissionFromUserOrg(orgID, userID, permID uint) error {
    return s.orgGrantRepo.RevokePermissionFromUser(orgID, userID, permID)
}

func (s *AccessControlService) UserHasRole(userID uint, roleKey string) (bool, error) {
    roles, err := s.grantRepo.GetUserRoles(userID)
    if err != nil { return false, err }
    for _, r := range roles { if r.Key == roleKey { return true, nil } }
    return false, nil
}

func (s *AccessControlService) UserHasPermission(userID uint, permKey string) (bool, error) {
    perms, err := s.ResolveFinalUserPermissions(userID)
    if err != nil { return false, err }
    for _, p := range perms { if p.Key == permKey { return true, nil } }
    return false, nil
}

func (s *AccessControlService) ResolveFinalUserPermissions(userID uint) ([]models.Permission, error) {
    direct, err := s.grantRepo.GetUserPermissions(userID)
    if err != nil { return nil, err }
    roles, err := s.grantRepo.GetUserRoles(userID)
    if err != nil { return nil, err }
    permMap := map[uint]models.Permission{}
    for _, p := range direct { permMap[p.ID] = p }
    for _, r := range roles {
        perms, err := s.roleRepo.GetPermissions(r.ID)
        if err != nil { return nil, err }
        for _, p := range perms { permMap[p.ID] = p }
    }
    out := make([]models.Permission, 0, len(permMap))
    for _, p := range permMap { out = append(out, p) }
    return out, nil
}

func (s *AccessControlService) ResolveFinalUserPermissionsInOrg(orgID, userID uint) ([]models.Permission, error) {
    globalPerms, err := s.grantRepo.GetUserPermissions(userID)
    if err != nil { return nil, err }
    globalRoles, err := s.grantRepo.GetUserRoles(userID)
    if err != nil { return nil, err }
    orgPerms, err := s.orgGrantRepo.GetUserPermissionsInOrg(orgID, userID)
    if err != nil { return nil, err }
    orgRoles, err := s.orgGrantRepo.GetUserRolesInOrg(orgID, userID)
    if err != nil { return nil, err }
    rolePerms := []models.Permission{}
    for _, r := range globalRoles {
        p, err := s.roleRepo.GetPermissions(r.ID)
        if err != nil { return nil, err }
        rolePerms = append(rolePerms, p...)
    }
    orgRolePerms := []models.Permission{}
    for _, r := range orgRoles {
        p, err := s.roleRepo.GetPermissions(r.ID)
        if err != nil { return nil, err }
        orgRolePerms = append(orgRolePerms, p...)
    }
    all := append(globalPerms, rolePerms...)
    all = append(all, orgPerms...)
    all = append(all, orgRolePerms...)
    uniq := map[uint]models.Permission{}
    for _, p := range all { uniq[p.ID] = p }
    out := make([]models.Permission, 0, len(uniq))
    for _, p := range uniq { out = append(out, p) }
    return out, nil
}

func (s *AccessControlService) UserHasPermissionInOrg(orgID, userID uint, permKey string) (bool, error) {
    perms, err := s.ResolveFinalUserPermissionsInOrg(orgID, userID)
    if err != nil { return false, err }
    for _, p := range perms { if p.Key == permKey { return true, nil } }
    return false, nil
}

func (s *AccessControlService) UserHasRoleInOrg(orgID, userID uint, roleKey string) (bool, error) {
    orgRoles, err := s.orgGrantRepo.GetUserRolesInOrg(orgID, userID)
    if err != nil { return false, err }
    globalRoles, err := s.grantRepo.GetUserRoles(userID)
    if err != nil { return false, err }
    all := append(orgRoles, globalRoles...)
    for _, r := range all { if r.Key == roleKey { return true, nil } }
    return false, nil
}
