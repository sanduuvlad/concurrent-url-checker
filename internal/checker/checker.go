package checker

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

func CheckURLStatus(ctx context.Context, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return 0, fmt.Errorf("Create request: %w", err)
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	response, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()

	return response.StatusCode, nil
}
