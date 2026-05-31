package domain

import (
	"time"
)

type Employee struct {
	ID           int    `gorm:"primaryKey;autoIncrement"`
	DepartmentID int    `gorm:"not null;index"`
	FullName     string `gorm:"type:varchar(200);not null"`
	Position     string `gorm:"type:varchar(200);not null"`
	HiredAt      *time.Time
	CreatedAt    time.Time   `gorm:"autoCreateTime"`
	Department   *Department `gorm:"foreignKey:DepartmentID"`
}

func (Employee) TableName() string {
	return "employees"
}
