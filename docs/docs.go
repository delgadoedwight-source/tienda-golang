// Package docs contiene las definiciones go-swagger (parámetros y respuestas)
// que la CLI de go-swagger usa para generar el spec OpenAPI 2.0 en docs/swagger.json.
//
// Regenerar el spec:
//
//	swagger generate spec -o docs/swagger.json -m ./cmd/api
//
// Validarlo:
//
//	swagger validate docs/swagger.json
package docs

// swagger:parameters registerUser
type registerUserParams struct {
	// Datos de registro del usuario
	// in: body
	Body struct {
		// Nombre completo
		// required: true
		Name string `json:"name"`
		// Correo electrónico
		// required: true
		// format: email
		Email string `json:"email"`
		// Contraseña (mínimo 6 caracteres)
		// required: true
		// min length: 6
		Password string `json:"password"`
	}
}

// swagger:parameters loginUser
type loginUserParams struct {
	// Credenciales de acceso
	// in: body
	Body struct {
		// Correo electrónico
		// required: true
		// format: email
		Email string `json:"email"`
		// Contraseña
		// required: true
		Password string `json:"password"`
	}
}

// swagger:parameters createProduct
type createProductParams struct {
	// Datos del producto
	// in: body
	Body struct {
		// Nombre del producto
		// required: true
		Name string `json:"name"`
		// Descripción del producto
		Description string `json:"description"`
		// Precio unitario
		// required: true
		Price float64 `json:"price"`
		// Stock disponible
		// required: true
		Stock int `json:"stock"`
		// Categoría
		// required: true
		Category string `json:"category"`
		// URL de la imagen
		ImageURL string `json:"image_url"`
	}
}

// swagger:parameters updateProduct
type updateProductParams struct {
	// ID del producto
	// in: path
	// required: true
	ID uint `json:"id"`

	// Datos del producto
	// in: body
	Body struct {
		// Nombre del producto
		// required: true
		Name string `json:"name"`
		// Descripción del producto
		Description string `json:"description"`
		// Precio unitario
		// required: true
		Price float64 `json:"price"`
		// Stock disponible
		// required: true
		Stock int `json:"stock"`
		// Categoría
		// required: true
		Category string `json:"category"`
		// URL de la imagen
		ImageURL string `json:"image_url"`
	}
}

// swagger:parameters uploadProductImage
type uploadProductImageParams struct {
	// Imagen del producto (solo PNG o JPG)
	// in: formData
	// required: true
	// type: file
	Image interface{} `json:"image"`
}

// swagger:parameters getProduct
type getProductParams struct {
	// ID del producto
	// in: path
	// required: true
	ID uint `json:"id"`
}

// swagger:parameters deleteProduct
type deleteProductParams struct {
	// ID del producto
	// in: path
	// required: true
	ID uint `json:"id"`
}

// swagger:parameters listProducts
type listProductsParams struct {
	// Filtrar por categoría
	// in: query
	Category string `json:"category"`
	// Número de página (default 1)
	// in: query
	Page int `json:"page"`
	// Tamaño de página (default 10, máx 100)
	// in: query
	Limit int `json:"limit"`
}

// swagger:parameters createOrder
type createOrderParams struct {
	// Productos de la orden
	// in: body
	Body struct {
		// required: true
		Items []struct {
			// ID del producto
			// required: true
			ProductID uint `json:"product_id"`
			// Cantidad
			// required: true
			Quantity int `json:"quantity"`
		} `json:"items"`
	}
}

// swagger:parameters getOrder
type getOrderParams struct {
	// ID de la orden
	// in: path
	// required: true
	ID uint `json:"id"`
}

// swagger:parameters updateOrderStatus
type updateOrderStatusParams struct {
	// ID de la orden
	// in: path
	// required: true
	ID uint `json:"id"`
	// Nuevo estado
	// in: body
	Body struct {
		// required: true
		// enum: pending,paid,shipped,delivered,cancelled
		Status string `json:"status"`
	}
}

// swagger:response userResponse
type userResponse struct {
	// in: body
	Body struct {
		ID    uint   `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
		Role  string `json:"role"`
	}
}

// swagger:response loginResponse
type loginResponse struct {
	// in: body
	Body struct {
		Token string `json:"token"`
		User  struct {
			ID    uint   `json:"id"`
			Name  string `json:"name"`
			Email string `json:"email"`
			Role  string `json:"role"`
		} `json:"user"`
	}
}

// swagger:response productResponse
type productResponse struct {
	// in: body
	Body struct {
		ID          uint    `json:"id"`
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Price       float64 `json:"price"`
		Stock       int     `json:"stock"`
		Category    string  `json:"category"`
		ImageURL    string  `json:"image_url"`
	}
}

// swagger:response productListResponse
type productListResponse struct {
	// in: body
	Body struct {
		Data []struct {
			ID          uint    `json:"id"`
			Name        string  `json:"name"`
			Description string  `json:"description"`
			Price       float64 `json:"price"`
			Stock       int     `json:"stock"`
			Category    string  `json:"category"`
			ImageURL    string  `json:"image_url"`
		} `json:"data"`
		Total int64 `json:"total"`
		Page  int   `json:"page"`
		Limit int   `json:"limit"`
	}
}

// swagger:response imageUploadResponse
type imageUploadResponse struct {
	// in: body
	Body struct {
		ImageURL string `json:"image_url"`
	}
}

// swagger:response orderResponse
type orderResponse struct {
	// in: body
	Body struct {
		ID     uint `json:"id"`
		UserID uint `json:"user_id"`
		Items  []struct {
			ProductID uint    `json:"product_id"`
			Name      string  `json:"name"`
			Quantity  int     `json:"quantity"`
			UnitPrice float64 `json:"unit_price"`
		} `json:"items"`
		Total  float64 `json:"total"`
		Status string  `json:"status"`
	}
}

// swagger:response orderListResponse
type orderListResponse struct {
	// in: body
	Body []struct {
		ID     uint    `json:"id"`
		UserID uint    `json:"user_id"`
		Total  float64 `json:"total"`
		Status string  `json:"status"`
	}
}

// swagger:response errorResponse
type errorResponse struct {
	// in: body
	Body struct {
		Error   string `json:"error"`
		Message string `json:"message,omitempty"`
	}
}

// swagger:response noContent
type noContent struct {
}
