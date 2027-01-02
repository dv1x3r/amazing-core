package services

import (
	"context"
	"crypto/sha1"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
	"github.com/dv1x3r/amazing-core/tools"
	"github.com/dv1x3r/w2go/w2db"
)

type ImportResult struct {
	ImportedFiles     int `json:"imported_files"`
	SkippedFiles      int `json:"skipped_files"`
	GeneratedMetadata int `json:"generated_metadata"`
	RemovedCopies     int `json:"removed_copies"`
}

type ImportOptions struct {
	ImportPath       string `json:"import_path"`
	GenerateMetadata bool   `json:"generate_metadata"`
}

func (s *Service) ImportFromFolder(ctx context.Context, options ImportOptions) (*ImportResult, error) {
	const op = "api.Service.ImportFromFolder"

	var cacheScript []byte
	if options.GenerateMetadata {
		if err := s.python.Ensure(ctx, metadataPythonPackages...); err != nil {
			return nil, wrap.IfErr(op, err)
		}
		script, err := tools.FS.ReadFile("cache.py")
		if err != nil {
			return nil, wrap.IfErr(op, err)
		}
		cacheScript = script
	}

	s.importMu.Lock()
	defer s.importMu.Unlock()

	// some old game cache files do not have CDNID (OID) in their names
	// because of that I decided to use custom OID range for this kind of files
	// it starts with class-0 type-0 server-1 number-1
	nextGeneratedOID, err := s.getNextGeneratedOID(ctx)
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	// The game keeps unpacked copies of the bundles in its own cache,
	// they have the same content, so only the bundles are imported.
	bundledHashes, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[string]{
		Query: `
			select packed.value ->> '$.hash'
			from blob.asset_file as af
			join json_each(af.metadata, '$.bundle.assets') as packed
			where af.metadata ->> '$.file.type' like 'AssetBundle/%'
				and packed.value ->> '$.hash' is not null;
		`,
		Scan: func(rows *sql.Rows, hash *string) error {
			return rows.Scan(hash)
		},
	})
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}
	isBundled := make(map[string]bool, len(bundledHashes))
	for _, hash := range bundledHashes {
		isBundled[hash] = true
	}

	result := &ImportResult{}
	metadataManifest := map[string]MetadataManifestEntry{}

	err = filepath.WalkDir(options.ImportPath, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if entry.IsDir() {
			if strings.HasSuffix(entry.Name(), "_assets") {
				return filepath.SkipDir
			}
			return nil
		}

		fileName := entry.Name()
		if shouldSkipCacheFile(fileName) {
			result.SkippedFiles++
			s.logger.Debug(op, "path", path, "status", "skipped")
			return nil
		}

		isGeneratedOID := false
		cdnid := cdnidFromFileName(fileName)
		if _, err := types.OIDFromCDNID(cdnid); err != nil {
			cdnid = types.OIDFromInt64(nextGeneratedOID).CDNID()
			isGeneratedOID = true
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("cdnid: %s, path: %s, err: %w", cdnid, path, err)
		}

		hashBytes := sha1.Sum(data)
		hashString := hex.EncodeToString(hashBytes[:])

		if isBundled[hashString] {
			result.SkippedFiles++
			s.logger.Debug(op, "path", path, "status", "skipped, unpacked copy of a bundle")
			return nil
		}

		// No transaction around the import, it would block the writes of the game.
		inserted, err := s.insertIntoDB(ctx, cdnid, data, hashString)
		if err != nil {
			return fmt.Errorf("cdnid: %s, path: %s, err: %w", cdnid, path, err)
		}

		if isGeneratedOID && inserted {
			nextGeneratedOID++
		}

		if inserted {
			result.ImportedFiles++
			s.logger.Debug(op, "cdnid", cdnid, "path", path, "status", "imported")
		} else {
			result.SkippedFiles++
			s.logger.Debug(op, "cdnid", cdnid, "path", path, "status", "skipped")
		}

		if options.GenerateMetadata {
			if _, exists := metadataManifest[hashString]; !exists {
				metadataManifest[hashString] = MetadataManifestEntry{FilePath: path}
			}
		}

		return nil
	})
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	if options.GenerateMetadata {
		if err := s.generateMetadata(ctx, cacheScript, metadataManifest); err != nil {
			return nil, wrap.IfErr(op, err)
		}
		result.GeneratedMetadata = len(metadataManifest)

		// The copies of the new bundles are known only now, from the metadata of the bundles.
		res, err := s.store.DB().ExecContext(ctx, `
			delete from blob.asset_file
			where hash in (
				select packed.value ->> '$.hash'
				from blob.asset_file as af
				join json_each(af.metadata, '$.bundle.assets') as packed
				where af.metadata ->> '$.file.type' like 'AssetBundle/%'
			);
		`)
		if err != nil {
			return nil, wrap.IfErr(op, err)
		}
		removedCopies, err := res.RowsAffected()
		if err != nil {
			return nil, wrap.IfErr(op, err)
		}
		result.RemovedCopies = int(removedCopies)
	}

	s.logger.Info("cache files import: finished",
		"imported_files", result.ImportedFiles,
		"skipped_files", result.SkippedFiles,
		"generated_metadata", result.GeneratedMetadata,
		"removed_copies", result.RemovedCopies,
	)

	return result, nil
}

func shouldSkipCacheFile(fileName string) bool {
	fileName = strings.ToLower(fileName)

	if strings.HasPrefix(fileName, ".") {
		return true
	}

	if strings.HasSuffix(fileName, ".meta.json") || strings.HasSuffix(fileName, ".zip") {
		return true
	}

	if strings.HasPrefix(fileName, "(1)") || strings.HasSuffix(fileName, "(1)") {
		return true
	}

	if strings.HasPrefix(fileName, "(2)") || strings.HasSuffix(fileName, "(2)") {
		return true
	}

	switch fileName {
	case "index.txt", "__info":
		return true
	default:
		return false
	}
}

func cdnidFromFileName(fileName string) string {
	ext := filepath.Ext(fileName)
	return fileName[:len(fileName)-len(ext)]
}

// getNextGeneratedOID checks both tables, the imported files are not in asset before the assets import.
func (s *Service) getNextGeneratedOID(ctx context.Context) (int64, error) {
	var lastGeneratedOID int64
	row := s.store.DB().QueryRowContext(ctx, "select coalesce(max(gsfoid), 1099511627777) as last from asset where (gsfoid >> 40) & 0xFF = 1;")
	if err := row.Scan(&lastGeneratedOID); err != nil {
		return 0, err
	}

	cdnids, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[string]{
		Query: "select cdnid from blob.asset_file;",
		Scan: func(rows *sql.Rows, cdnid *string) error {
			return rows.Scan(cdnid)
		},
	})
	if err != nil {
		return 0, err
	}
	for _, cdnid := range cdnids {
		if oid, err := types.OIDFromCDNID(cdnid); err == nil && oid.Server == 1 {
			lastGeneratedOID = max(lastGeneratedOID, oid.Int64())
		}
	}

	return lastGeneratedOID + 1, nil
}

func (s *Service) insertIntoDB(ctx context.Context, cdnid string, blob []byte, hash string) (inserted bool, err error) {
	res, err := s.store.DB().ExecContext(ctx, "insert or ignore into blob.asset_file (cdnid, blob, hash) values (?, ?, ?);", cdnid, blob, hash)
	if err != nil {
		return false, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}
