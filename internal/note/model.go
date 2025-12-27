package note  
import "time"

type Note struct {
	ID string `gorm:"primaryKey;size:36"`
	Title string `gorm:"size:200;not null"`
	Content string `gorm:"type:text;not null"`
	Phone string `gorm:"type:text;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
