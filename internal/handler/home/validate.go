package home

import (
	"errors"
	"net/http"
	"strconv"
)

type HomeQuery struct {
	Page  int
	Limit int
}

func parseHomeQuery(r *http.Request) (HomeQuery, error) {
	q := HomeQuery{
		Page:  1,
		Limit: 30,
	}

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		page, err := strconv.Atoi(pageStr)
		if err != nil {
			return q, errors.New("page must be a number")
		}
		if page < 1 {
			return q, errors.New("page must be greater than 0")
		}
		q.Page = page
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil {
			return q, errors.New("limit must be a number")
		}
		if limit < 1 {
			return q, errors.New("limit must be greater than 0")
		}
		if limit > 100 {
			return q, errors.New("limit must be less than 100")
		}
		q.Limit = limit
	}

	return q, nil
}
