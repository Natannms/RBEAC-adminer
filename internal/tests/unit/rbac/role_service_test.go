package rbac_test

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "github.com/valeai/multitenant-auth-service/internal/models"
    svc "github.com/valeai/multitenant-auth-service/internal/services/rbac"
)

type mockRoleRepo struct{ mock.Mock }
func (m *mockRoleRepo) Create(name, key string) (*models.Role, error){ args:=m.Called(name,key); return args.Get(0).(*models.Role), args.Error(1)}
func (m *mockRoleRepo) GetByKey(key string) (*models.Role, error){ args:=m.Called(key); if args.Get(0)==nil { return nil, args.Error(1)}; return args.Get(0).(*models.Role), args.Error(1)}
func (m *mockRoleRepo) List() ([]models.Role, error){ args:=m.Called(); return args.Get(0).([]models.Role), args.Error(1)}
func (m *mockRoleRepo) AssignPermission(roleID, permID uint) error{ args:=m.Called(roleID,permID); return args.Error(0)}
func (m *mockRoleRepo) GetPermissions(roleID uint) ([]models.Permission, error){ args:=m.Called(roleID); return args.Get(0).([]models.Permission), args.Error(1)}

func TestRoleService_Create(t *testing.T){
    m := new(mockRoleRepo)
    m.On("Create","Admin","admin").Return(&models.Role{ID:1,Key:"admin"}, nil)
    s := svc.NewRoleService(m)
    r, err := s.CreateRole("Admin","admin")
    assert.NoError(t, err)
    assert.Equal(t, "admin", r.Key)
}

