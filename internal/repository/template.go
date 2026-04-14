package repository

type TemplateRepository struct {
	*Repository
}

func NewTemplateRepository(repo *Repository) *TemplateRepository {
	return &TemplateRepository{repo}
}
