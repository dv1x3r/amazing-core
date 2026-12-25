package db

import (
	"database/sql"
	"io/fs"
)

type Store interface {
	Open() error
	Close() error
	DB() *sql.DB
	DriverName() string
	MigrateUp(fsys fs.FS, dir string) error
	MigrateFile(fsys fs.FS, fileName string) error
	IsErrConstraintUnique(err error) bool
	IsErrConstraintTrigger(err error) bool
	IsErrConstraintForeignKey(err error) bool
}
