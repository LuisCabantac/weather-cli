package weather

import (
	"encoding/json"
	"net/http"
)

func Fetch[T any](url string, dst *T) error {
	r, err := http.Get(url)
	if err != nil {
		return err
	}

	defer r.Body.Close()

	err = json.NewDecoder(r.Body).Decode(&dst)
	if err != nil {
		return err
	}

	return nil
}
