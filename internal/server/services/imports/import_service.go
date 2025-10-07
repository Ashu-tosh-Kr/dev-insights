package imports

import "github.com/jackc/pgx/v5/pgxpool"

type ImportService struct {
	db            *pgxpool.Pool
	ImportFactory ImportFactory
}

func NewImportService(db *pgxpool.Pool) *ImportService {
	return &ImportService{db: db, ImportFactory: ImportFactory{}}
}
