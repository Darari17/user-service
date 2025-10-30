package seeders

import "gorm.io/gorm"

type Registry struct {
	db *gorm.DB
}

type ISeederRegsitry interface {
	Run()
}

func NewSeederRegsitry(db *gorm.DB) ISeederRegsitry {
	return &Registry{
		db: db,
	}
}

func (r *Registry) Run() {
	RunRoleSeeder(r.db)
	RunUserSeeder(r.db)
}
