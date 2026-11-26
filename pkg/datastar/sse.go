// Package datastar integra el SDK de Datastar con Fiber v3.
package datastar

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"

	"github.com/gofiber/fiber/v3"
	ds "github.com/starfederation/datastar-go/datastar"
)

// sseWriter adapta el writer de Fiber a la interfaz http.ResponseWriter
// que espera el SDK de Datastar.
type sseWriter struct {
	w      *bufio.Writer
	header http.Header
}

func (s *sseWriter) Header() http.Header         { return s.header }
func (s *sseWriter) WriteHeader(statusCode int)  {}
func (s *sseWriter) Write(p []byte) (int, error) { return s.w.Write(p) }

// Flush implementa http.Flusher.
func (s *sseWriter) Flush() {
	_ = s.w.Flush()
}

// FlushError es usado por http.ResponseController para vaciar el buffer.
func (s *sseWriter) FlushError() error {
	return s.w.Flush()
}

// Stream inicia una respuesta Server-Sent Events de Datastar sobre Fiber.
// El callback recibe el generador de eventos del SDK para parchear el DOM.
func Stream(c fiber.Ctx, fn func(sse *ds.ServerSentEventGenerator) error) error {
	c.Set(fiber.HeaderContentType, "text/event-stream")
	c.Set(fiber.HeaderCacheControl, "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no")

	// Request sintético: el SDK solo necesita el contexto, el protocolo y
	// el Accept-Encoding. Evita depender del ciclo de vida del Ctx de Fiber.
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept-Encoding", c.Get(fiber.HeaderAcceptEncoding))

	return c.SendStreamWriter(func(w *bufio.Writer) {
		sse := ds.NewSSE(&sseWriter{w: w, header: make(http.Header)}, req)
		_ = fn(sse)
	})
}

// ReadSignals decodifica las señales enviadas por Datastar en la petición.
func ReadSignals(c fiber.Ctx, dst any) error {
	raw := c.Body()
	// En peticiones GET/DELETE Datastar envía las señales en ?datastar=<json>.
	if len(raw) == 0 {
		raw = []byte(c.Query("datastar"))
	}
	if len(raw) == 0 {
		return nil
	}

	// Datastar envía las señales como JSON plano en el body.
	if err := json.Unmarshal(raw, dst); err == nil {
		return nil
	}

	// Compatibilidad con el sobre {"datastar": {...}} de algunas versiones.
	var envelope struct {
		Datastar json.RawMessage `json:"datastar"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return err
	}
	if len(envelope.Datastar) == 0 {
		return nil
	}
	return json.Unmarshal(envelope.Datastar, dst)
}
