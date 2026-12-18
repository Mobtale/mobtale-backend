package rules

import (
	"strings"
	"unicode/utf8"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

// ValidateNewUser trims the input and checks that the role's scope matches:
// a brand user names a brand, a publisher user a publisher, a super admin
// neither.
func ValidateNewUser(u models.NewDashboardUser) (models.NewDashboardUser, error) {
	u.Name = strings.TrimSpace(u.Name)
	u.BrandID = strings.TrimSpace(u.BrandID)
	u.PublisherID = strings.TrimSpace(u.PublisherID)
	if u.Name == "" || utf8.RuneCountInString(u.Name) > models.MaxNameLength {
		return models.NewDashboardUser{}, models.ErrInvalidName
	}
	hasBrand, hasPublisher := u.BrandID != "", u.PublisherID != ""
	switch u.Role {
	case models.RoleSuperAdmin:
		if hasBrand || hasPublisher {
			return models.NewDashboardUser{}, models.ErrInvalidScope
		}
	case models.RoleBrand:
		if !hasBrand || hasPublisher {
			return models.NewDashboardUser{}, models.ErrInvalidScope
		}
	case models.RolePublisher:
		if !hasPublisher || hasBrand {
			return models.NewDashboardUser{}, models.ErrInvalidScope
		}
	default:
		return models.NewDashboardUser{}, models.ErrInvalidRole
	}
	return u, nil
}
