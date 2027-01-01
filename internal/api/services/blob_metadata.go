package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/dv1x3r/amazing-core/internal/lib/python"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
)

var metadataPythonPackages = []python.Package{
	{
		Spec:        "git+https://github.com/dv1x3r/UnityPy.git@test",
		ImportCheck: "import UnityPy",
	},
	{
		Spec:        "mutagen",
		ImportCheck: "import mutagen",
	},
	{
		Spec:        "Pillow",
		ImportCheck: "from PIL import Image",
	},
}

type MetadataManifest struct {
	Files []MetadataManifestEntry `json:"files"`
}

type MetadataManifestEntry struct {
	FilePath string `json:"file_path"`
	JSONPath string `json:"json_path"`
}

func (s *Service) generateMetadata(ctx context.Context, cacheScript []byte, entries map[string]MetadataManifestEntry) error {
	const op = "api.Service.generateMetadata"
	if len(entries) == 0 {
		return nil
	}

	tmpDir, err := os.MkdirTemp("", "amazing-core-blob-metadata-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	metadataDir := filepath.Join(tmpDir, "metadata")
	if err := os.MkdirAll(metadataDir, 0o755); err != nil {
		return err
	}

	for hash, entry := range entries {
		entry.JSONPath = filepath.Join(metadataDir, hash+".meta.json")
		entries[hash] = entry
	}

	manifestPath := filepath.Join(tmpDir, "manifest.json")
	if err := writeMetadataManifest(manifestPath, entries); err != nil {
		return err
	}

	s.logger.Debug(op, "tmp_dir", tmpDir, "manifest", manifestPath, "files", len(entries))

	streamOutput := s.logger.Handler().Enabled(ctx, slog.LevelDebug)
	if err := s.python.RunScript(ctx, cacheScript, streamOutput, "--manifest", manifestPath); err != nil {
		return fmt.Errorf("run cache tool: %w", err)
	}

	// No transaction, an update rewrites the whole file row and would block the writes of the game.
	for hash, entry := range entries {
		if err := s.updateMetadata(ctx, hash, entry); err != nil {
			return err
		}
	}

	return nil
}

func writeMetadataManifest(path string, entries map[string]MetadataManifestEntry) error {
	manifest := MetadataManifest{
		Files: make([]MetadataManifestEntry, 0, len(entries)),
	}
	for _, entry := range entries {
		manifest.Files = append(manifest.Files, entry)
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (s *Service) updateMetadata(ctx context.Context, hash string, entry MetadataManifestEntry) error {
	metadata, err := os.ReadFile(entry.JSONPath)
	if err != nil {
		return fmt.Errorf("read metadata file: hash: %s, path: %s, err: %w", hash, entry.FilePath, err)
	}

	// The file name is not always the CDNID, so the OID comes from the imported row.
	var cdnid string
	row := s.store.DB().QueryRowContext(ctx, "select cdnid from blob.asset_file where hash = ?;", hash)
	if err := row.Scan(&cdnid); errors.Is(err, sql.ErrNoRows) {
		return nil // another file with the same CDNID is already imported
	} else if err != nil {
		return fmt.Errorf("select cdnid: hash: %s, path: %s, err: %w", hash, entry.FilePath, err)
	}

	oid, err := types.OIDFromCDNID(cdnid)
	if err != nil {
		return fmt.Errorf("decode cdnid: %s, path: %s, err: %w", cdnid, entry.FilePath, err)
	}

	const query = `
		update blob.asset_file
		set metadata = jsonb_set(?, '$.file.oid', cast(? as text)), updated_at = unixepoch()
		where hash = ?;
	`
	if _, err = s.store.DB().ExecContext(ctx, query, string(metadata), oid, hash); err != nil {
		return fmt.Errorf("update metadata: hash: %s, path: %s, err: %w", hash, entry.FilePath, err)
	}

	return nil
}
