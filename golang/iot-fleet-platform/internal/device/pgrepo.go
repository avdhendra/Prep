package device
import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PGRepo struct{ db *pgxpool.Pool }
func NewPGRepo(db *pgxpool.Pool) *PGRepo { return &PGRepo{db: db} }

func (r *PGRepo) Get(ctx context.Context, id string) (*Device, error) {
	row := r.db.QueryRow(ctx, `SELECT id, model, fleet_id, status, created_at FROM devices WHERE id=$1`, id)
	d := &Device{}
	if err := row.Scan(&d.ID, &d.Model, &d.FleetID, &d.Status, &d.CreatedAt); err != nil { return nil, err }
	return d, nil
}

func (r *PGRepo) Create(ctx context.Context, d *Device) error {
	_, err := r.db.Exec(ctx, `INSERT INTO devices (id, model, fleet_id, status, created_at) VALUES ($1,$2,$3,$4,$5)`,
		d.ID, d.Model, d.FleetID, d.Status, d.CreatedAt)
	return err
}
