package service

import "context"

type TransactionManager interface {
	Run(ctx context.Context, fn func(ctx context.Context) error) error
}

type TemplateRepository interface{}

type TemplateService struct {
	templateRepo TemplateRepository
	trm          TransactionManager
}

func NewTemplateService(templateRepo TemplateRepository, trm TransactionManager) *TemplateService {
	return &TemplateService{
		templateRepo: templateRepo,
		trm:          trm,
	}
}
