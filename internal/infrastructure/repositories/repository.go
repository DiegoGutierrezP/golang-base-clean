package repositories

import (
	"errors"

	"gorm.io/gorm"
)

type Repository[T any] struct {
	DB *gorm.DB
}

func (r *Repository[T]) Create(entity *T) error {
	return r.DB.Create(entity).Error
}

func (r *Repository[T]) Update(entity *T) error {
	return r.DB.Save(entity).Error
}

func (r *Repository[T]) Delete(entity *T) error {
	return r.DB.Delete(entity).Error
}

func (r *Repository[T]) CountById(id any) (int64, error) {
	var total int64
	err := r.DB.Model(new(T)).Where("id = ?", id).Count(&total).Error
	return total, err
}

// func (r *Repository[T]) FindById(entity *T, id any) error {
// 	return r.DB.Where("id = ?", id).Take(entity).Error
// }

func (r *Repository[T]) FindById(id any) (*T, error) {
	var entity T
	result := r.DB.Where("id = ?", id).First(&entity)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return &entity, nil
}

func (r *Repository[T]) FindAll() ([]T, error) {
	var records []T
	err := r.DB.Find(&records).Error
	return records, err
}
