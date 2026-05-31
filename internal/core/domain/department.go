package domain

import (
	"time"
)

type Department struct {
	ID        int          `gorm:"primaryKey;autoIncrement"`
	Name      string       `gorm:"type:varchar(200);not null"`
	ParentID  *int         `gorm:"index"`
	CreatedAt time.Time    `gorm:"autoCreateTime"`
	Parent    *Department  `gorm:"foreignKey:ParentID"`
	Children  []Department `gorm:"foreignKey:ParentID"`
	Employees []Employee   `gorm:"foreignKey:DepartmentID"`
}

func (Department) TableName() string {
	return "departments"
}
