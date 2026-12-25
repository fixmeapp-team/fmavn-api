package catalog

import (
	"context"
	"net/http"

	"go.laravel.com/web"
)

// FindServiceName returns the name of a service by language. It reports false
// when there is no such service or it is hidden, so it cannot be booked.
func FindServiceName(ctx context.Context, serviceId string) (map[string]string, bool, error) {
	foundService, err := findVisibleService(ctx, serviceId)
	if err != nil {
		if web.StatusOf(err) == http.StatusNotFound {
			return nil, false, nil
		}

		return nil, false, err
	}

	return readText(foundService.Name), true, nil
}
