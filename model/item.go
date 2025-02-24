package model

import (
	"time"
)

type Item struct {
	ItemID                   int        `gorm:"column:item_id;primaryKey;autoIncrement"`
	Name                     string     `gorm:"column:name"`
	Category                 *string    `gorm:"column:category"`
	BuyDate                  *time.Time `gorm:"column:buy_date"`
	BuyPrice                 *float64   `gorm:"column:buy_price"`
	UsageFrequencyPeriodDay  *int       `gorm:"column:usage_frequency_period_day"`
	UsageFrequencyPeriodTime *int       `gorm:"column:usage_frequency_period_time"`
	ColumnName               *int       `gorm:"column:column_name"`
	UpdatedAt                time.Time  `gorm:"column:updated_at;default:CURRENT_TIMESTAMP;autoUpdateTime"`
	CreatedAt                time.Time  `gorm:"column:created_at;default:CURRENT_TIMESTAMP;autoCreateTime"`
}

func (Item) TableName() string {
	return "items"
}
