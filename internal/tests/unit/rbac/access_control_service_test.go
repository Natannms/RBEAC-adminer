package rbac_test

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "github.com/valeai/multitenant-auth-service/internal/models"
    svc "github.com/valeai/multitenant-auth-service/internal/services/rbac"
)

type mockGrantRepo struct{ mock.Mock }
func (m *mockGrantRepo) GrantRoleToUser(userID, roleID uint) error{ args:=m.Called(userID,roleID); return args.Error(0)}
func (m *mockGrantRepo) RevokeRoleFromUser(userID, roleID uint) error{ args:=m.Called(userID,roleID); return args.Error(0)}
func (m *mockGrantRepo) GetUserRoles(userID uint) ([]models.Role, error){ args:=m.Called(userID); return args.Get(0).([]models.Role), args.Error(1)}
func (m *mockGrantRepo) GrantPermissionToUser(userID, permID uint) error{ args:=m.Called(userID,permID); return args.Error(0)}
func (m *mockGrantRepo) RevokePermissionFromUser(userID, permID uint) error{ args:=m.Called(userID,permID); return args.Error(0)}
func (m *mockGrantRepo) GetUserPermissions(userID uint) ([]models.Permission, error){ args:=m.Called(userID); return args.Get(0).([]models.Permission), args.Error(1)}

type mockRoleRepo2 struct{ mock.Mock }
func (m *mockRoleRepo2) Create(name, key string) (*models.Role, error){ return nil,nil }
func (m *mockRoleRepo2) GetByKey(key string) (*models.Role, error){ return nil,nil }
func (m *mockRoleRepo2) List() ([]models.Role, error){ return nil,nil }
func (m *mockRoleRepo2) AssignPermission(roleID, permID uint) error{ return nil }
func (m *mockRoleRepo2) GetPermissions(roleID uint) ([]models.Permission, error){ args:=m.Called(roleID); return args.Get(0).([]models.Permission), args.Error(1)}

type mockPermRepo2 struct{ mock.Mock }
func (m *mockPermRepo2) Create(name, key string) (*models.Permission, error){ return nil,nil }
func (m *mockPermRepo2) GetByKey(key string) (*models.Permission, error){ return nil,nil }
func (m *mockPermRepo2) List() ([]models.Permission, error){ return nil,nil }

func TestAccessControl_ResolvePermissions(t *testing.T){
    g := new(mockGrantRepo)
    r := new(mockRoleRepo2)
    p := new(mockPermRepo2)
    g.On("GetUserPermissions", uint(1)).Return([]models.Permission{{ID:2, Key:"user.update"}}, nil)
    g.On("GetUserRoles", uint(1)).Return([]models.Role{{ID:1, Key:"admin"}}, nil)
    r.On("GetPermissions", uint(1)).Return([]models.Permission{{ID:3, Key:"user.create"}}, nil)
    ac := svc.NewAccessControlService(g,r,p,nil)
    perms, err := ac.ResolveFinalUserPermissions(1)
    assert.NoError(t, err)
    assert.Len(t, perms, 2)
}

func TestAccessControl_UserHasPermissionInOrg(t *testing.T){
    g := new(mockGrantRepo)
    r := new(mockRoleRepo2)
    p := new(mockPermRepo2)
    org := new(mockOrgRepo)
    g.On("GetUserPermissions", uint(10)).Return([]models.Permission{}, nil)
    g.On("GetUserRoles", uint(10)).Return([]models.Role{}, nil)
    org.On("GetUserPermissionsInOrg", uint(1), uint(10)).Return([]models.Permission{{ID:5, Key:"project.create"}}, nil)
    org.On("GetUserRolesInOrg", uint(1), uint(10)).Return([]models.Role{}, nil)
    ac := svc.NewAccessControlService(g,r,p,org)
    has, err := ac.UserHasPermissionInOrg(1,10,"project.create")
    assert.NoError(t, err)
    assert.True(t, has)
}

type mockOrgRepo struct{ mock.Mock }
func (m *mockOrgRepo) GrantRoleToUser(orgID, userID, roleID uint) error{ return nil }
func (m *mockOrgRepo) RevokeRoleFromUser(orgID, userID, roleID uint) error{ return nil }
func (m *mockOrgRepo) GetUserRolesInOrg(orgID, userID uint) ([]models.Role, error){ args:=m.Called(orgID,userID); return args.Get(0).([]models.Role), args.Error(1)}
func (m *mockOrgRepo) GrantPermissionToUser(orgID, userID, permID uint) error{ return nil }
func (m *mockOrgRepo) RevokePermissionFromUser(orgID, userID, permID uint) error{ return nil }
func (m *mockOrgRepo) GetUserPermissionsInOrg(orgID, userID uint) ([]models.Permission, error){ args:=m.Called(orgID,userID); return args.Get(0).([]models.Permission), args.Error(1)}
