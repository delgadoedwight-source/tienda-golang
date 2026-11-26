package handler

import (
	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	"github.com/cleanarch/ecommerce-api/pkg/upload"
	"github.com/gofiber/fiber/v3"
)

// UploadHandler maneja la subida de imágenes.
type UploadHandler struct {
	uploadConfig upload.Config
}

// NewUploadHandler crea una nueva instancia de UploadHandler.
func NewUploadHandler(cfg upload.Config) *UploadHandler {
	return &UploadHandler{uploadConfig: cfg}
}

// swagger:route POST /api/v1/products/upload-image products uploadProductImage
//
// Sube una imagen de producto (multipart/form-data).
//
//	Security:
//	  BearerAuth:
//
//	Consumes:
//	  multipart/form-data
//
//	Responses:
//	  200: imageUploadResponse
//	  400: errorResponse
//	  401: errorResponse
//	  403: errorResponse
func (h *UploadHandler) UploadProductImage(c fiber.Ctx) error {
	file, err := c.FormFile("image")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "image file is required"})
	}

	imageURL, err := upload.SaveImage(file, h.uploadConfig)
	if err != nil {
		if err.Error() == "invalid file type: only PNG and JPG are allowed" {
			return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: err.Error()})
		}
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(dto.ImageUploadResponse{ImageURL: imageURL})
}
