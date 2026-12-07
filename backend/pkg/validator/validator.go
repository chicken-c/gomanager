package validator

import (
	"errors"
	"reflect"
	"strings"
	"sync"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/zh"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	zhtranslations "github.com/go-playground/validator/v10/translations/zh"

	"github.com/gomanager/gomanager/pkg/errcode"
)

var (
	once       sync.Once
	translator ut.Translator
)

// Init 初始化 Gin 内置 validator 的中文翻译器与 JSON 标签名提取
func Init() {
	once.Do(func() {
		v, ok := binding.Validator.Engine().(*validator.Validate)
		if !ok {
			return
		}
		v.RegisterTagNameFunc(func(fld reflect.StructField) string {
			tag := fld.Tag.Get("json")
			if tag == "" {
				tag = fld.Tag.Get("form")
			}
			name := strings.SplitN(tag, ",", 2)[0]
			if name == "-" || name == "" {
				return fld.Name
			}
			return name
		})

		zhLocale := zh.New()
		uni := ut.New(zhLocale, zhLocale)
		trans, found := uni.GetTranslator("zh")
		if found {
			_ = zhtranslations.RegisterDefaultTranslations(v, trans)
			translator = trans
		}
	})
}

// TranslateError 将 Gin 绑定或 validator 校验错误翻译为中文友好的 AppError
func TranslateError(err error) *errcode.AppError {
	Init()
	if err == nil {
		return nil
	}

	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		msgs := make([]string, 0, len(ve))
		for _, fe := range ve {
			if translator != nil {
				msgs = append(msgs, fe.Translate(translator))
			} else {
				msgs = append(msgs, fe.Error())
			}
		}
		return errcode.ErrInvalidParam.WithMessage("参数校验失败: " + strings.Join(msgs, "; "))
	}

	return errcode.ErrInvalidParam.WithMessage("请求参数格式错误: " + err.Error())
}
