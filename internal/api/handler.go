package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/billy4479/yt/internal/ytdlp"
)

type Handler struct {
	runner *ytdlp.Runner
}

func NewHandler(runner *ytdlp.Runner) *Handler {
	return &Handler{runner: runner}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", h.handleHealth)
	mux.HandleFunc("GET /api/info", h.handleInfo)
	mux.HandleFunc("GET /api/stream", h.handleStream)
	mux.HandleFunc("GET /api/audio", h.handleAudio)
}

func (h *Handler) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) handleInfo(w http.ResponseWriter, r *http.Request) {
	rawURL := r.URL.Query().Get("url")
	if err := ytdlp.ValidateURL(rawURL); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	info, err := h.runner.Inspect(r.Context(), rawURL)
	if err != nil {
		log.Printf("inspect error for %q: %v", rawURL, err)
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, info)
}

func (h *Handler) handleStream(w http.ResponseWriter, r *http.Request) {
	rawURL := r.URL.Query().Get("url")
	formatID := r.URL.Query().Get("format")
	if err := ytdlp.ValidateURL(rawURL); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := ytdlp.ValidateFormatID(formatID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "no-store")

	sw := &streamingWriter{w: w}
	if err := h.runner.StreamFormat(r.Context(), rawURL, formatID, sw); err != nil {
		if r.Context().Err() != nil {
			return
		}
		log.Printf("stream error (%s, format %s): %v", rawURL, formatID, err)
		if !sw.wroteHeader {
			writeError(w, http.StatusBadGateway, err.Error())
		}
	}
}

func (h *Handler) handleAudio(w http.ResponseWriter, r *http.Request) {
	rawURL := r.URL.Query().Get("url")
	title := r.URL.Query().Get("title")
	if err := ytdlp.ValidateURL(rawURL); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	filename := ytdlp.SanitizeFilename(title) + ".mp3"
	sw := &streamingWriter{
		w: w,
		onFirstWrite: func() {
			w.Header().Set("Content-Type", "audio/mpeg")
			w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
			w.Header().Set("Cache-Control", "no-store")
		},
	}

	if err := h.runner.StreamAudioMP3(r.Context(), rawURL, sw); err != nil {
		if r.Context().Err() != nil {
			return
		}
		log.Printf("audio stream error (%s): %v", rawURL, err)
		if !sw.wroteHeader {
			writeError(w, http.StatusBadGateway, err.Error())
		}
	}
}

type streamingWriter struct {
	w            http.ResponseWriter
	onFirstWrite func()
	wroteHeader  bool
}

func (s *streamingWriter) Write(p []byte) (int, error) {
	if !s.wroteHeader {
		if s.onFirstWrite != nil {
			s.onFirstWrite()
		}
		s.wroteHeader = true
	}
	n, err := s.w.Write(p)
	if flusher, ok := s.w.(http.Flusher); ok {
		flusher.Flush()
	}
	return n, err
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
