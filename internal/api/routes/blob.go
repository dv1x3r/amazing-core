package routes

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/dv1x3r/amazing-core/internal/api/services"
	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/w2go/w2"
)

// cdnWriteTimeout lets a 110 MB asset download at about 0.5 Mbit/s.
const cdnWriteTimeout = 30 * time.Minute

func (h *Handler) GetBlob(w http.ResponseWriter, r *http.Request) error {
	// The web client is on another address, without this the browser does not give it the files.
	w.Header().Set("Access-Control-Allow-Origin", "*")
	data, hash, err := h.svc.GetBlobData(r.Context(), r.PathValue("cdnid"))
	if errors.Is(err, services.ErrBlobFileNotFound) {
		return wrap.WithHTTPStatus(err, http.StatusNotFound)
	} else if err != nil {
		return err
	}
	// The server WriteTimeout cuts big assets (up to 110 MB) on slow connections.
	deadline := time.Now().Add(cdnWriteTimeout)
	if err := http.NewResponseController(w).SetWriteDeadline(deadline); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	// The browser keeps the file, and asks every time whether it is still the same.
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", `"`+hash+`"`)
	// ServeContent sends Content-Length, supports Range requests, and answers 304 when the ETag is the same.
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
	return nil
}

func (h *Handler) GetBlobMetadata(w http.ResponseWriter, r *http.Request) error {
	metadata, err := h.svc.GetBlobMetadata(r.Context(), r.PathValue("cdnid"))
	if errors.Is(err, services.ErrBlobFileNotFound) {
		return wrap.WithHTTPStatus(err, http.StatusNotFound)
	} else if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, err = w.Write([]byte(metadata))
	return err
}

func (h *Handler) GetBlobGrid(w http.ResponseWriter, r *http.Request) error {
	req, err := w2.ParseGetGridRequest(r.URL.Query().Get("request"))
	if err != nil {
		return wrap.WithHTTPStatus(err, http.StatusBadRequest)
	}
	res, err := h.svc.GetBlobGrid(r.Context(), req)
	if err != nil {
		return err
	}
	return res.Write(w)
}

func (h *Handler) PostBlobRemove(w http.ResponseWriter, r *http.Request) error {
	req, err := w2.ParseRemoveGridRequest(r.Body)
	if err != nil {
		return wrap.WithHTTPStatus(err, http.StatusBadRequest)
	}
	if err := h.svc.DeleteFiles(r.Context(), req); err != nil {
		return err
	}
	return w2.NewSuccessResponse().Write(w, http.StatusOK)
}

func (h *Handler) PostBlobImport(w http.ResponseWriter, r *http.Request) error {
	req, err := w2.ParseSaveFormRequest[services.ImportOptions](r.Body)
	if err != nil {
		return wrap.WithHTTPStatus(err, http.StatusBadRequest)
	}
	// A big cache takes longer than the server WriteTimeout.
	if err := http.NewResponseController(w).SetWriteDeadline(time.Time{}); err != nil {
		return err
	}
	result, err := h.svc.ImportFromFolder(r.Context(), req.Record)
	if err != nil {
		return err
	}
	res := w2.NewSuccessResponse()
	res.Message = fmt.Sprintf(
		"Import completed: %d imported, %d skipped, %d metadata generated, %d unpacked copies removed",
		result.ImportedFiles, result.SkippedFiles, result.GeneratedMetadata, result.RemovedCopies,
	)
	return res.Write(w, http.StatusOK)
}

func (h *Handler) PostBlobExtract(w http.ResponseWriter, r *http.Request) error {
	req, err := w2.ParseSaveFormRequest[services.ExtractOptions](r.Body)
	if err != nil {
		return wrap.WithHTTPStatus(err, http.StatusBadRequest)
	}
	// A big cache takes longer than the server WriteTimeout.
	if err := http.NewResponseController(w).SetWriteDeadline(time.Time{}); err != nil {
		return err
	}
	result, err := h.svc.ExtractFiles(r.Context(), req.Record)
	if err != nil {
		return err
	}
	res := w2.NewSuccessResponse()
	res.Message = fmt.Sprintf("Extraction completed: %d files extracted", result.ExtractedFiles)
	return res.Write(w, http.StatusOK)
}
