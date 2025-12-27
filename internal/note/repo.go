package note

import "gorm.io/gorm"

type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo {
	return &Repo{db: db}
}

func (r *Repo) Create(n *Note) error {
	return r.db.Create(n).Error
}

func (r *Repo) Get(id string) (*Note, error) {
	var n Note
	if err := r.db.First(&n, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *Repo) List(limit, offset int) ([]Note, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var notes []Note
	err := r.db.Order("created_at desc").Limit(limit).Offset(offset).Find(&notes).Error
	return notes, err
}

func (r *Repo) Update(n *Note) error {
	return r.db.Model(&Note{}).Where("id = ?", n.ID).Updates(map[string]any{"title": n.Title, "content": n.Content, "phone": n.Phone, "updated_at": n.UpdatedAt}).Error
}

func (r *Repo) Delete(id string) error {
	return r.db.Delete(&Note{}, "id = ?", id).Error
}
