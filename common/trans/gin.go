package trans

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/zh"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	zh_trans "github.com/go-playground/validator/v10/translations/zh"
)

var ErrTrans *Trans

type Trans struct {
	uni      *ut.UniversalTranslator
	validate *validator.Validate
	trans    ut.Translator
}

// NewTrans 创建翻译器
func NewTrans() (*Trans, error) {
	// 初始化翻译器
	t := new(Trans)
	zhtr := zh.New()
	t.uni = ut.New(zhtr, zhtr)
	t.trans, _ = t.uni.GetTranslator("zh")

	// 创建 validator
	t.validate = binding.Validator.Engine().(*validator.Validate)
	t.validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("zh"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	// 注册翻译器
	if err := zh_trans.RegisterDefaultTranslations(t.validate, t.trans); err != nil {
		return nil, err
	}
	return t, nil
}

// Translate 翻译错误信息
func (t *Trans) Translate1(err error) map[string][]string {
	var result = make(map[string][]string)

	errors := err.(validator.ValidationErrors)

	for _, err := range errors {
		result[err.Field()] = append(result[err.Field()], err.Translate(t.trans))
	}
	return result
}
func (t *Trans) Translate(err error) string {
	//var result = make(map[string][]string)

	errors, ok := err.(validator.ValidationErrors)
	if !ok {
		return err.Error()

	}
	//for _, err := range errors {
	//result[err.Field()] = append(result[err.Field()], err.Translate(t.trans))
	//}
	if len(errors) > 0 {
		fmt.Println("f:", errors[0].StructField())
		return errors[0].Translate(t.trans)
	}
	return ""
}
