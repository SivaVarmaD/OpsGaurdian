package approval

import "context"

type RepositoryInterface interface {
	Create(
		ctx context.Context,
		req Request,
	) error

	UpdateStatus(
		ctx context.Context,
		id int64,
		status string,
		reviewer string,
		comments string,
	) error
}