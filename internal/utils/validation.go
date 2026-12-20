package utils

import (
	"strings"

	"github.com/rl404/akatsuki/internal/errors"
	"github.com/rl404/fairy/validation"
	"github.com/rl404/fairy/validation/playground"
	"gorm.io/gorm/schema"
)

var val validation.Validator

func init() {
	val = playground.New(true)
	val.RegisterModifier("no_space", modNoSpace)
	val.RegisterValidatorError("required", valErrRequired)
	val.RegisterValidatorError("gte", valErrGTE)
	val.RegisterValidatorError("gt", valErrGT)
	val.RegisterValidatorError("lte", valErrLTE)
	val.RegisterValidatorError("lt", valErrLT)
	val.RegisterValidatorError("oneof", valErrOneOf)
	val.RegisterValidatorError("datetime", valErrDatetime)
}

// Validate to validate struct using validate tag.
// Use pointer.
func Validate(data interface{}) error {
	return val.Validate(data)
}

func modNoSpace(in string, _ ...string) string {
	return strings.ReplaceAll(in, " ", "")
}

func valErrRequired(f string, param ...string) error {
	return errors.ErrRequiredField(camelToSnake(f))
}

func valErrGTE(f string, param ...string) error {
	return errors.ErrGTEField(camelToSnake(f), param[0])
}

func valErrGT(f string, param ...string) error {
	return errors.ErrGTField(camelToSnake(f), param[0])
}

func valErrLTE(f string, param ...string) error {
	return errors.ErrLTEField(camelToSnake(f), param[0])
}

func valErrLT(f string, param ...string) error {
	return errors.ErrLTField(camelToSnake(f), param[0])
}

func valErrOneOf(f string, param ...string) error {
	return errors.ErrOneOfField(camelToSnake(f), param[0])
}

func valErrDatetime(f string, param ...string) error {
	return errors.ErrDatetimeField(camelToSnake(f), param[0])
}

func camelToSnake(name string) string {
	return schema.NamingStrategy{}.ColumnName("", name)
}
