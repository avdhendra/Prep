package device
import "context"
type Repository interface {
	Get(ctx context.Context, id string) (*Device, error)
	Create(ctx context.Context, d *Device) error
}
