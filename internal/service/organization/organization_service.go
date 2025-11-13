package organization

import (
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/valeai/multitenant-auth-service/internal/domain"
	repo "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

var (
	ErrOrganizationNameRequired = errors.New("organization name is required")
	ErrSlugAlreadyExists        = errors.New("organization slug already exists")
)

type OrganizationServiceImpl struct {
	orgRepo repo.OrganizationRepository
}

func NewOrganizationService(orgRepo repo.OrganizationRepository) OrganizationService {
	return &OrganizationServiceImpl{orgRepo: orgRepo}
}

func (s *OrganizationServiceImpl) CreateOrganization(ownerID uuid.UUID, name string) (*domain.Organization, error) {
	if strings.TrimSpace(name) == "" {
		return nil, ErrOrganizationNameRequired
	}

	slug := strings.ToLower(strings.TrimSpace(name))
	slug = strings.ReplaceAll(slug, " ", "-")

	existing, err := s.orgRepo.FindBySlug(slug)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrSlugAlreadyExists
	}

	org := &domain.Organization{
		ID:          uuid.New(),
		Name:        name,
		Slug:        slug,
		OwnerUserID: ownerID,
	}

	if err := s.orgRepo.Create(org); err != nil {
		return nil, err
	}
	return org, nil
}

func (s *OrganizationServiceImpl) UpdateOrganization(id uuid.UUID, name string) (*domain.Organization, error) {
    if strings.TrimSpace(name) == "" {
        return nil, ErrOrganizationNameRequired
    }
    org, err := s.orgRepo.FindByID(id)
    if err != nil {
        return nil, err
    }
    if org == nil {
        return nil, errors.New("organization not found")
    }
    org.Name = name
    return org, s.orgRepo.Update(org)
}

func (s *OrganizationServiceImpl) GetOrganizationByID(id uuid.UUID) (*domain.Organization, error) {
	return s.orgRepo.FindByID(id)
}

func (s *OrganizationServiceImpl) GetOrganizationBySlug(slug string) (*domain.Organization, error) {
    return s.orgRepo.FindBySlug(slug)
}

func (s *OrganizationServiceImpl) ListAllOrganizations() ([]domain.Organization, error) {
    return s.orgRepo.ListAll()
}

func (s *OrganizationServiceImpl) ListOrganizationsByUser(userID uuid.UUID) ([]domain.Organization, error) {
    return s.orgRepo.ListByUser(userID)
}
