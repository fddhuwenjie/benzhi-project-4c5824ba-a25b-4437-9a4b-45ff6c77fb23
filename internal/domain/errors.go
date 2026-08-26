package domain

import "errors"

var (
	ErrNotFound         = errors.New("演练个案不存在")
	ErrInvalid          = errors.New("输入不符合业务规则")
	ErrConflict         = errors.New("版本冲突")
	ErrArchived         = errors.New("演练个案已封存，禁止修改")
	ErrInvalidState     = errors.New("当前状态不允许该操作")
	ErrPreflightBlocked = errors.New("启动预检仍有阻断项")
	ErrOutOfSequence    = errors.New("检查点必须按既定顺序记录")
	ErrDeviationBlocked = errors.New("存在未受控偏差，禁止继续推进")
)

type RuleError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *RuleError) Error() string { return e.Message }

func rule(code, message string) error {
	return &RuleError{Code: code, Message: message}
}
