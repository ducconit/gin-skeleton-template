package validator

import (
	"app/validator/rules"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/locales"
	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/vi"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	enTranslation "github.com/go-playground/validator/v10/translations/en"
	viTranslation "github.com/go-playground/validator/v10/translations/vi"
	"golang.org/x/text/language"
)

var (
	V *validator.Validate
	T ut.Translator
)

type Option struct {
	Language       language.Tag
	GetTagNameFunc func(fld reflect.StructField) string
	Validator      *validator.Validate
	RegisterRules  func(v *validator.Validate)
}

func Setup(option Option) error {
	if option.Validator == nil {
		V = validator.New(validator.WithRequiredStructEnabled())
	} else {
		V = option.Validator
	}
	var locale locales.Translator
	var translation func(v *validator.Validate, trans ut.Translator) (err error)
	switch option.Language {
	case language.Vietnamese:
		locale = vi.New()
		translation = viTranslation.RegisterDefaultTranslations
	default:
		locale = en.New()
		option.Language = language.English
		translation = enTranslation.RegisterDefaultTranslations
	}
	uni := ut.New(locale, locale)
	trans, found := uni.GetTranslator(option.Language.String())
	if !found {
		return fmt.Errorf("failed to get translator")
	}
	translation(V, trans)
	T = trans
	if option.GetTagNameFunc == nil {
		option.GetTagNameFunc = func(fld reflect.StructField) string {
			names := []string{"json", "form", "query"}
			for _, name := range names {
				if name := fld.Tag.Get(name); name != "" {
					return name
				}
			}
			return fld.Name
		}
	}
	V.RegisterTagNameFunc(option.GetTagNameFunc)

	registerRules(V)

	if option.RegisterRules != nil {
		option.RegisterRules(V)
	}

	return nil
}

func registerRules(v *validator.Validate) {
	v.RegisterValidation("email", rules.EmailValidate)
}

func RegisterTranslation(tag string, fn func(ut ut.Translator) error, fn2 func(ut ut.Translator, fe validator.FieldError) string) error {
	return V.RegisterTranslation(tag, T, fn, fn2)
}

func TranslateFieldError(e validator.FieldError) string {
	return e.Translate(T)
}

func FormatErrorWithCustomMessage(errs validator.ValidationErrors, messages map[string]string) map[string]any {
	data := make(map[string]any, len(errs))
	for _, e := range errs {
		t := e.ActualTag()
		f := e.Field()
		if msg, ok := messages[f+"."+t]; ok {
			data[f] = strings.ReplaceAll(msg, "{"+t+"}", e.Param())
		} else {
			data[f] = TranslateFieldError(e)
		}
	}
	return data
}
