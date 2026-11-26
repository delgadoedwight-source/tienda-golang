package docs

import _ "embed"

// SwaggerJSON contiene el spec OpenAPI 2.0 generado por la CLI de go-swagger
// (swagger generate spec -o docs/swagger.json -m ./cmd/api).
//
//go:embed swagger.json
var SwaggerJSON []byte
