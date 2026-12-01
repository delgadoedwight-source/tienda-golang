package repository

import (
	"strings"

	"github.com/cleanarch/ecommerce-api/domain"
	"github.com/cleanarch/ecommerce-api/entity"
	"gorm.io/gorm"
)

// userRepository implementa domain.UserRepository con GORM.
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository crea una nueva implementación de UserRepository.
func NewUserRepository(db *gorm.DB) domain.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(user *entity.User) error {
	return r.db.Create(user).Error
}

// Update persiste los cambios de un usuario existente (por ejemplo, el
// contador de intentos fallidos y la fecha de bloqueo).
func (r *userRepository) Update(user *entity.User) error {
	return r.db.Save(user).Error
}

func (r *userRepository) FindByEmail(email string) (*entity.User, error) {
	var user entity.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByID(id uint) (*entity.User, error) {
	var user entity.User
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// FindAllWithOrderCount lista usuarios filtrados por nombre y agrega la
// cantidad de órdenes de cada uno. El conteo se resuelve en una sola consulta
// agrupada para evitar N+1.
func (r *userRepository) FindAllWithOrderCount(name string, page, limit int) ([]domain.UserWithOrderCount, int64, error) {
	var users []entity.User
	var total int64

	query := r.db.Model(&entity.User{})
	if name != "" {
		query = query.Where("LOWER(name) LIKE ?", "%"+strings.ToLower(name)+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}

	if err := query.Offset(offset).Limit(limit).Order("id DESC").Find(&users).Error; err != nil {
		return nil, 0, err
	}

	counts := make(map[uint]int64, len(users))
	if len(users) > 0 {
		ids := make([]uint, len(users))
		for i, user := range users {
			ids[i] = user.ID
		}

		type orderCountRow struct {
			UserID uint
			Total  int64
		}

		var rows []orderCountRow
		if err := r.db.Model(&entity.Order{}).
			Select("user_id, COUNT(*) AS total").
			Where("user_id IN ?", ids).
			Group("user_id").
			Scan(&rows).Error; err != nil {
			return nil, 0, err
		}
		for _, row := range rows {
			counts[row.UserID] = row.Total
		}
	}

	result := make([]domain.UserWithOrderCount, len(users))
	for i := range users {
		result[i] = domain.UserWithOrderCount{
			User:       users[i],
			OrderCount: counts[users[i].ID],
		}
	}

	return result, total, nil
}
