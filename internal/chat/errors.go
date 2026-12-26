package chat

import (
	"database/sql"
	"errors"

	validation "ganigeorgiev.com/pocketbase/ozzo-validation/v4"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
)

// Convert unexpected errors into HTTP 500 responses.
func handleErrors(e *event) error {
	err := e.Next()
	if err == nil {
		return nil
	}

	var apiErr *router.ApiError
	if errors.As(err, &apiErr) {
		return err
	}

	var fields validation.Errors
	if errors.As(err, &fields) {
		return router.NewApiError(422, "Validation failed.", fields)
	}

	return e.InternalServerError("Internal server error.", err)
}

// Expected client-facing business errors.
func fail(status int, msg string) error {
	return router.NewApiError(status, msg, nil)
}

func missing() error {
	return fail(404, "Workspace or resource not found")
}

func found(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return missing()
	}

	return err
}

func uniqueConflict(err error) bool {
	var fields validation.Errors
	if !errors.As(err, &fields) {
		return false
	}

	for _, field := range fields {
		var issue validation.Error

		if errors.As(field, &issue) &&
			issue.Code() == "validation_not_unique" {
			return true
		}
	}

	return false
}
