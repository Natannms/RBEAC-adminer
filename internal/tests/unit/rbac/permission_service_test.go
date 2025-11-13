package rbac_test

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "github.com/valeai/multitenant-auth-service/internal/models"
    svc "github.com/valeai/multitenant-auth-service/internal/services/rbac"
)

type mockPermRepo struct{ mock.Mock }
func (m *mockPermRepo) Create(name, key string) (*models.Permission, error) { args := m.Called(name, key); return args.Get(0).(*models.Permission), args.Error(1) }
func (m *mockPermRepo) GetByKey(key string) (*models.Permission, error) { args := m.Called(key); if args.Get(0)==nil { return nil, args.Error(1) }; return args.Get(0).(*models.Permission), args.Error(1) }
func (m *mockPermRepo) List() ([]models.Permission, error) { args := m.Called(); return args.Get(0).([]models.Permission), args.Error(1) }

func TestPermissionService_Create(t *testing.T){
    m := new(mockPermRepo)
    m.On("Create","User Create","user.create").Return(&models.Permission{ID:1,Key:"user.create"}, nil)
    s := svc.NewPermissionService(m)
    p, err := s.CreatePermission("User Create","user.create")
    assert.NoError(t, err)
    assert.Equal(t, "user.create", p.Key)
}

