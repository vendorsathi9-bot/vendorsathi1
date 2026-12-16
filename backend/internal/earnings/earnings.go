package earnings

import (
	"errors"
	"math"
)

var ErrInvalidInput = errors.New("invalid earning inputs")

// Estimate rounds road-distance pay to the nearest paise, then applies the
// configured minimum. Distances are metres; rates and results are paise.
func Estimate(distanceMetres, minimumPaise, ratePaisePerKm int64) (int64, error) {
	if distanceMetres < 0 || minimumPaise < 0 || ratePaisePerKm < 0 {
		return 0, ErrInvalidInput
	}
	if ratePaisePerKm > 0 && distanceMetres > (math.MaxInt64-500)/ratePaisePerKm {
		return 0, ErrInvalidInput
	}
	amount := (distanceMetres*ratePaisePerKm + 500) / 1000
	if amount < minimumPaise {
		return minimumPaise, nil
	}
	return amount, nil
}
