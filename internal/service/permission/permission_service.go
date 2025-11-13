package permission

import (
    "errors"
    "strings"

    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

var (
    ErrPermissionKeyRequired = errors.New("permission key is required")
)

type PermissionServiceImpl struct {
    permRepo repo.PermissionRepository
}

func NewPermissionService(permRepo repo.PermissionRepository) PermissionService {
    return &PermissionServiceImpl{
        permRepo: permRepo,
    }
}

func (s *PermissionServiceImpl) CreatePermission(key, description string) (*domain.Permission, error) {
    if strings.TrimSpace(key) == "" {
        return nil, ErrPermissionKeyRequired
    }

    existing, err := s.permRepo.FindByKey(key)
    if err != nil {
        return nil, err
    }
    if existing != nil {
        return existing, nil
    }

    perm := &domain.Permission{
        ID:          uuid.New(),
        Key:         key,
        Description: description,
    }

    if err := s.permRepo.Create(perm); err != nil {
        return nil, err
    }

    return perm, nil
}

func (s *PermissionServiceImpl) ListPermissions() ([]domain.Permission, error) {
    return s.permRepo.ListAll()
}

func (s *PermissionServiceImpl) GetPermissionByKey(key string) (*domain.Permission, error) {
    return s.permRepo.FindByKey(key)
}
