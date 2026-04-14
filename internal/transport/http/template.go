package handler

type TemplateService interface{}

type TemplateHandler struct {
	templateService TemplateService
}

func NewTemplateHandler(templateService TemplateService) *TemplateHandler {
	return &TemplateHandler{
		templateService: templateService,
	}
}
