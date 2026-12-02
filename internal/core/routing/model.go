// Package routing 提供不依赖数据库、HTTP 框架或桌面的模型匹配与账号选择规则。
package routing

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode"
)

// MaxModelLength 是客户端模型名与别名的字节上限，客户端可见的装饰模型名同样适用。
const MaxModelLength = 128

// ErrInvalidInput 表示模型名或待改写正文不符合协议。
var ErrInvalidInput = errors.New("routing: invalid input")

// ValidModel 校验客户端模型名与别名。
//
// 除原有的 ASCII 字母数字与 `-_.:/` 外，还接受空格、半角括号和非 ASCII 字母数字：
// 独立路由模式会把服务商名写成 `模型(服务商名)` 发布给客户端，因此这类名字必须
// 既能被客户端发回，也能通过目录校验。控制字符、其它标点与首尾空格仍然拒绝。
func ValidModel(model string) bool {
	if len(model) == 0 || len(model) > MaxModelLength || strings.TrimSpace(model) != model {
		return false
	}
	for _, char := range model {
		switch {
		case char >= 'a' && char <= 'z', char >= 'A' && char <= 'Z', char >= '0' && char <= '9':
		case char == '-', char == '_', char == '.', char == ':', char == '/', char == ' ', char == '(', char == ')':
		case char > unicode.MaxASCII && (unicode.IsLetter(char) || unicode.IsDigit(char)):
		default:
			return false
		}
	}
	return true
}

// RewriteModel 只改写顶层 model；其余提供商参数保持 JSON 语义不变。
func RewriteModel(body []byte, model string) ([]byte, error) {
	if !ValidModel(model) {
		return nil, ErrInvalidInput
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil || fields == nil {
		return nil, ErrInvalidInput
	}
	encoded, err := json.Marshal(model)
	if err != nil {
		return nil, ErrInvalidInput
	}
	fields["model"] = encoded
	return json.Marshal(fields)
}
