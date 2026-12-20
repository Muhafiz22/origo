package helper

import (
	"backend/internal/apperr"

	"github.com/pocketbase/pocketbase/core"
)

func CanAccessCourse(courseRecord *core.Record) error {
	if courseRecord.GetFloat("price") > 0 {
		return apperr.ErrForbidden
	}

	return nil
}
