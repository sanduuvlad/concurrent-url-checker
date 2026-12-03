package input

import "errors"

var ErrURLs = errors.New("Error: no URLs provided")

func GetURLs(args []string) ([]string, error) {
	if len(args) == 0 {
		return args, ErrURLs
	}

	return args, nil
}
