package main

import (
	"log/slog"
	"time"

	"github.com/ekamal22/Calculator/backend/internal/currency"
	"github.com/ekamal22/Calculator/backend/internal/httpapi"
)

// featureEnv is what a feature may need to build itself: the process
// environment (for settings the feature loads on its own, such as the exchange
// rates) and the logger.
type featureEnv struct {
	Getenv func(string) string
	Logger *slog.Logger
}

// features lists the API endpoint groups, in the same order as the tabs in the
// frontend (Simple, Scientific, Currency). Health is part of the core and is
// registered by httpapi.NewHandler itself.
//
// A feature whose settings are invalid makes this return an error, and the
// process stops at startup with that message.
//
// Registration points for the remaining modes. Each mode replaces only its own
// marked line, and the lines are kept apart by blank lines so that two modes
// built in parallel merge without conflict:
//   - Simple mode adds its operations feature on the line marked [M2].
//   - Currency mode adds its currency feature on the line marked [M3]. It also
//     builds the feature from env before the return statement.
func features(env featureEnv) ([]httpapi.Feature, error) {
	rates, err := currency.LoadConfig(env.Getenv)
	if err != nil {
		return nil, err
	}
	source := currency.NewSource(currency.NewFrankfurter(rates), rates, time.Now, env.Logger)

	return []httpapi.Feature{
		httpapi.NewOperations(), // Simple mode

		httpapi.NewEvaluate(), // Scientific mode

		httpapi.NewCurrency(currency.NewService(source)), // Currency mode
	}, nil
}
